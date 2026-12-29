//go:build integration

package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
)

// process adds a department and a process, and returns its ID.
func (c *client) process(ownerID string) string {
	c.Helper()
	department, id := uuid.New().String(), uuid.New().String()
	c.run("INSERT INTO core.departments (tenant_id, id, name) VALUES ($1, $2, 'SYNTHETIC')", c.tenant.String(), department)
	c.run(`INSERT INTO core.processes (tenant_id, id, department_id, name, owner_user_id, record_prefix)
		VALUES ($1, $2, $3, 'SYNTHETIC', $4, 'SYN')`, c.tenant.String(), id, department, ownerID)
	return id
}

// asOwner runs a change that the service itself may not make.
func (c *client) asOwner(sql string, arguments ...any) {
	c.Helper()
	database, err := postgres.Open(c.Context(), os.Getenv("OWNER_DATABASE_URL"))
	if err != nil {
		c.Fatal(err)
	}
	defer database.Close()
	err = database.InTenant(c.Context(), c.tenant, func(tx pgx.Tx) error { _, err := tx.Exec(c.Context(), sql, arguments...); return err })
	if err != nil {
		c.Fatal(err)
	}
}

func announced(process string, content []byte) fields {
	sum := sha256.Sum256(content)
	return fields{"processId": process, "name": "SYNTHETIC SOP.pdf", "contentType": "application/pdf",
		"sizeBytes": len(content), "sha256": hex.EncodeToString(sum[:])}
}

// upload announces one content and sends another, usually the same.
func (c *client) upload(process string, promised, sent []byte) (path string) {
	c.Helper()
	document := expect[api.SopDocument](c, c.send("POST", "/sop-documents", announced(process, promised)), 201)
	path = "/sop-documents/" + document.Id
	c.sendParts(path, sent)
	return path
}

func (c *client) sendParts(path string, content []byte) {
	c.Helper()
	links := expect[api.UploadLinks](c, c.send("POST", path+"/upload-links", nil), 200)
	for _, part := range links.Parts {
		from := (part.PartNumber - 1) * links.PartSizeBytes
		if err := c.files.Send(*part.Url, content[from:min(from+links.PartSizeBytes, len(content))]); err != nil {
			c.Fatal(err)
		}
	}
}

func (c *client) statuses() []string {
	return c.rows("SELECT scan_status || ' ' || (file_deleted_at IS NOT NULL) FROM core.sop_documents ORDER BY id")
}

func (c *client) stored(files, uploads int) {
	c.Helper()
	if gotFiles, gotUploads := c.files.Count(); gotFiles != files || gotUploads != uploads {
		c.Errorf("%d files and %d uploads in storage, want %d and %d", gotFiles, gotUploads, files, uploads)
	}
}

func TestAnUploadIsInterruptedAndFinished(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	process := c.process(id)
	content := append([]byte("%PDF-1.7 "), bytes.Repeat([]byte("s"), 11<<20)...)

	document := expect[api.SopDocument](owner, owner.send("POST", "/sop-documents", announced(process, content)), 201)
	if document.ScanStatus != api.SopDocumentScanStatusPending || document.UploadedBy.Id != id || document.UploadedBy.Name == "" ||
		document.SizeBytes != len(content) || document.ProcessId != process {
		t.Errorf("document = %+v", document)
	}
	path := "/sop-documents/" + document.Id
	owner.fails(owner.send("POST", path+"/complete", nil), 409, "invalid_state")
	links := expect[api.UploadLinks](owner, owner.send("POST", path+"/upload-links", nil), 200)
	if len(links.Parts) != 3 || links.PartSizeBytes != 5<<20 {
		t.Fatalf("links = %+v", links)
	}
	part := func(number int) []byte {
		return content[(number-1)*links.PartSizeBytes : min(number*links.PartSizeBytes, len(content))]
	}
	for _, number := range []int{3, 1} {
		if err := owner.files.Send(*links.Parts[number-1].Url, part(number)); err != nil {
			t.Fatal(err)
		}
	}
	owner.fails(owner.send("POST", path+"/complete", nil), 409, "invalid_state")

	// The connection comes back. The same key must not bring back the old links.
	owner.key = uuid.New().String()
	for range 2 {
		response := owner.send("POST", path+"/upload-links", nil)
		if response.Header.Get("Idempotency-Replayed") != "" {
			t.Error("signed links were stored")
		}
		links = expect[api.UploadLinks](owner, response, 200)
	}
	owner.key = ""
	if !links.Parts[0].IsUploaded || links.Parts[1].IsUploaded || !links.Parts[2].IsUploaded || links.Parts[0].Url != nil {
		t.Fatalf("links after a break = %+v", links)
	}
	if stored := owner.rows("SELECT coalesce(response_body::text, '') FROM core.idempotency_keys"); strings.Contains(strings.Join(stored, ""), "memory://") {
		t.Error("signed links are in the database")
	}
	if err := owner.files.Send(*links.Parts[1].Url, part(2)); err != nil {
		t.Fatal(err)
	}

	// The scanner stops at the worst moment. Nothing is lost, and nothing is accepted.
	owner.scanner.Failures = 2
	if response := owner.send("POST", path+"/complete", nil); response.Header.Get("Retry-After") == "" {
		t.Error("no time to try again")
	} else {
		owner.fails(response, 503, "dependency_unavailable")
	}
	if got := owner.statuses(); !slices.Equal(got, []string{"pending false"}) {
		t.Errorf("after a failed scan: %v", got)
	}
	for _, part := range expect[api.UploadLinks](owner, owner.send("POST", path+"/upload-links", nil), 200).Parts {
		if !part.IsUploaded {
			t.Errorf("part %d would be sent again", part.PartNumber)
		}
	}

	owner.scanner.Failures = 1 // One failure is tried again at once.
	for range 2 {
		if got := expect[api.SopDocument](owner, owner.send("POST", path+"/complete", nil), 200); got.ScanStatus != api.SopDocumentScanStatusClean {
			t.Errorf("finished = %+v", got)
		}
	}
	owner.fails(owner.send("POST", path+"/upload-links", nil), 409, "invalid_state")
	owner.stored(1, 0)
	events := owner.rows("SELECT action || ' ' || coalesce(outcome, '') || ' ' || (process_id IS NOT NULL AND department_id IS NOT NULL) FROM events.event_log WHERE subject_type = 'intake' ORDER BY recorded_at, id")
	if !slices.Equal(events, []string{"upload_started  true", "file_accepted clean true"}) {
		t.Errorf("events = %q", events)
	}
	for _, text := range owner.rows("SELECT payload::text FROM events.outbox") {
		if strings.Contains(text, "SOP.pdf") {
			t.Error("an event holds the name of a file")
		}
	}
}

func TestBadFilesAreRefusedAndDeleted(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	process := c.process(id)
	pdf, program, virus := []byte("%PDF-1.7 SYNTHETIC"), []byte("MZ\x90\x00 program"), []byte("%PDF-1.7 VIRUS")

	for name, test := range map[string]struct {
		promised, sent []byte
		code           string
		again          int
		againCode      string
	}{
		"renamed program": {program, program, "file_type_not_allowed", 409, "invalid_state"},
		"changed file":    {pdf, bytes.ToLower(pdf), "file_changed", 409, "invalid_state"},
		"virus":           {virus, virus, "file_infected", 422, "file_infected"},
	} {
		path := owner.upload(process, test.promised, test.sent)
		owner.fails(owner.send("POST", path+"/complete", nil), 422, test.code)
		owner.fails(owner.send("POST", path+"/complete", nil), test.again, test.againCode)
		owner.fails(owner.send("POST", path+"/upload-links", nil), 409, "invalid_state")
		if t.Failed() {
			t.Fatalf("%s was not refused", name)
		}
	}
	owner.stored(0, 0)
	if got := owner.statuses(); len(got) != 3 || slices.ContainsFunc(got, func(one string) bool { return one != "rejected true" && one != "infected true" }) {
		t.Errorf("documents = %v", got)
	}

	for field, test := range map[string]struct {
		value  any
		status int
		code   string
	}{
		"contentType": {"application/x-msdownload", 422, "file_type_not_allowed"},
		"sizeBytes":   {25<<20 + 1, 413, "file_too_large"},
		"sizeBytes ":  {0, 422, "validation_failed"},
		"sha256":      {strings.Repeat("A", 64), 422, "validation_failed"},
		"name":        {"a\nb", 422, "validation_failed"},
		"processId":   {uuid.New().String(), 422, "validation_failed"},
		"processId ":  {"wrong", 422, "validation_failed"},
		"text":        {"and a file", 400, "bad_request"},
		"unknown":     {true, 400, "bad_request"},
	} {
		body := announced(process, pdf)
		body[strings.TrimSpace(field)] = test.value
		owner.fails(owner.send("POST", "/sop-documents", body), test.status, test.code)
	}
	owner.key = "none"
	owner.fails(owner.send("POST", "/sop-documents", announced(process, pdf)), 400, "bad_request")
}

func TestPastedText(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	process := c.process(id)
	paste := func(text string) *http.Response {
		return owner.send("POST", "/sop-documents", fields{"processId": process, "name": "SYNTHETIC", "text": text})
	}
	// The largest text that the contract allows, with characters of several bytes.
	document := expect[api.SopDocument](owner, paste(strings.Repeat("₦", 500_000)), 201)
	if document.ScanStatus != api.SopDocumentScanStatusClean || document.ContentType != "text/plain" || document.SizeBytes != 1_500_000 {
		t.Errorf("document = %+v", document)
	}
	owner.fails(owner.send("POST", "/sop-documents/"+document.Id+"/upload-links", nil), 409, "invalid_state")
	owner.fails(paste(strings.Repeat("s", 500_001)), 413, "file_too_large")
	owner.fails(paste(" \n"), 422, "validation_failed")
	owner.fails(paste("VIRUS"), 422, "file_infected")
	owner.stored(1, 0)

	owner.files.Down = true
	owner.fails(paste("SYNTHETIC"), 503, "dependency_unavailable")
	owner.files.Down = false
	if got := owner.statuses(); len(got) != 3 || got[2] != "pending false" {
		t.Errorf("documents = %v", got)
	}
}

func TestOnlyTheOwnerOfTheProcessUploads(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	second, secondID := c.person("second@example.test", "process_owner")
	both, bothID := c.person("both@example.test", "process_owner")
	c.run("INSERT INTO core.role_assignments (tenant_id, id, user_id, role) VALUES ($1, gen_random_uuid(), $2, 'builder')", c.tenant.String(), bothID)
	process, pdf := c.process(id), []byte("%PDF-1.7 SYNTHETIC")
	path := owner.upload(process, pdf, pdf)

	other := newClient(t)
	stranger, _ := other.person("owner@example.test", "process_owner")
	for _, browser := range []*client{second, stranger} {
		browser.fails(browser.send("POST", "/sop-documents", announced(process, pdf)), 422, "validation_failed")
		browser.fails(browser.send("POST", path+"/upload-links", nil), 404, "not_found")
		browser.fails(browser.send("POST", path+"/complete", nil), 404, "not_found")
	}
	// A builder sees the process, but does not own it.
	both.fails(both.send("POST", "/sop-documents", announced(process, pdf)), 403, "not_allowed")
	both.fails(both.send("POST", path+"/upload-links", nil), 403, "not_allowed")
	both.fails(both.send("POST", path+"/complete", nil), 403, "not_allowed")

	c.run("UPDATE core.processes SET owner_user_id = $1", secondID)
	owner.fails(owner.send("POST", path+"/complete", nil), 404, "not_found")
	if got := expect[api.SopDocument](second, second.send("POST", path+"/complete", nil), 200); got.UploadedBy.Id != id {
		t.Errorf("the uploader became %+v", got.UploadedBy)
	}
}

func TestFinishingTwiceAtOnceHasOneEffect(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	process := c.process(id)
	for content, want := range map[string]int{"%PDF-1.7 SYNTHETIC": 200, "%PDF-1.7 VIRUS": 422} {
		path := owner.upload(process, []byte(content), []byte(content))
		statuses := make(chan int, 8)
		for range 8 {
			one := owner.browser()
			one.cookies["__Host-sl_access"] = owner.cookies["__Host-sl_access"]
			go func() { statuses <- one.send("POST", path+"/complete", nil).StatusCode }()
		}
		for range 8 {
			if status := <-statuses; status != want {
				t.Errorf("at once: %d, want %d", status, want)
			}
		}
	}
	if events := owner.rows("SELECT action FROM events.event_log WHERE action LIKE 'file_%' ORDER BY action"); !slices.Equal(events, []string{"file_accepted", "file_refused"}) {
		t.Errorf("events = %v", events)
	}
	owner.stored(1, 0)
}

func TestUnusedFilesAreRemoved(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	process, pdf := c.process(id), []byte("%PDF-1.7 SYNTHETIC")
	age := func(path string) {
		c.asOwner("UPDATE core.sop_documents SET created_at = now() - interval '25 hours' WHERE id = $1", strings.TrimPrefix(path, "/sop-documents/"))
	}
	old, recent, clean := owner.upload(process, pdf, pdf), owner.upload(process, pdf, pdf), owner.upload(process, pdf, pdf)
	expect[api.SopDocument](owner, owner.send("POST", clean+"/complete", nil), 200)
	age(old)
	age(clean)
	expect[api.SopDocument](owner, owner.send("POST", "/sop-documents", announced(process, pdf)), 201) // Never had an upload.

	// Storage fails first. The next round finds the same file again.
	owner.files.Down = true
	if err := owner.documents.RemoveUnused(t.Context(), owner.database); err == nil {
		t.Error("a file that could not be removed was not reported")
	}
	owner.files.Down = false
	if got := owner.statuses(); got[0] != "rejected false" {
		t.Errorf("while storage is down: %v", got)
	}
	if err := owner.documents.RemoveUnused(t.Context(), owner.database); err != nil {
		t.Fatal(err)
	}
	if got := owner.statuses(); !slices.Equal(got, []string{"rejected true", "pending false", "clean false", "pending false"}) {
		t.Errorf("documents = %v", got)
	}
	owner.stored(1, 1)
	owner.fails(owner.send("POST", old+"/complete", nil), 409, "invalid_state")
	expect[api.SopDocument](owner, owner.send("POST", recent+"/complete", nil), 200)
	if events := owner.rows("SELECT actor_type || ' ' || outcome FROM events.event_log WHERE outcome = 'abandoned'"); !slices.Equal(events, []string{"system abandoned"}) {
		t.Errorf("events = %v", events)
	}
	found, err := owner.database.FindUnusedSOPFiles(t.Context(), 100)
	if err != nil || len(found) != 0 {
		t.Errorf("still found: %v, %v", found, err)
	}
}

func TestUploadsAreLimited(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	process := c.process(id)
	c.limiter.uses["uploads/"+id] = 60
	owner.fails(owner.send("POST", "/sop-documents", announced(process, []byte("%PDF-"))), 429, "rate_limited")
	c.limiter.uses["file-checks/"+id] = 60
	owner.fails(owner.send("POST", "/sop-documents/"+uuid.New().String()+"/complete", nil), 429, "rate_limited")
}

func TestAWordFile(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	var content bytes.Buffer
	writer := zip.NewWriter(&content)
	for _, name := range []string{"[Content_Types].xml", "word/document.xml"} {
		if _, err := writer.Create(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	body := announced(c.process(id), content.Bytes())
	body["contentType"] = string(api.ApplicationvndOpenxmlformatsOfficedocumentWordprocessingmlDocument)
	path := "/sop-documents/" + expect[api.SopDocument](owner, owner.send("POST", "/sop-documents", body), 201).Id
	owner.sendParts(path, content.Bytes())
	expect[api.SopDocument](owner, owner.send("POST", path+"/complete", nil), 200)
}
