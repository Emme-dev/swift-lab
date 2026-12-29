//go:build integration

package main

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"uuid"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
)

// clean uploads a file that passes every check, and returns its ID.
func (c *client) clean(process string) string {
	c.Helper()
	content := []byte("%PDF-1.7 SYNTHETIC")
	path := c.upload(process, content, content)
	return expect[api.SopDocument](c, c.send("POST", path+"/complete", nil), 200).Id
}

func job(document string) fields { return fields{"sopDocumentId": document} }

func (c *client) requests() []string {
	return c.rows("SELECT payload::text FROM events.outbox WHERE subject = 'intake.job.requested' ORDER BY id")
}

func TestOneRequestMakesOneJob(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	process := c.process(id)
	document := owner.clean(process)

	owner.key = uuid.New().String()
	first := expect[api.IntakeJob](owner, owner.send("POST", "/intake-jobs", job(document)), 202)
	if first.State != api.IntakeJobStateQueued || first.ProcessId != process || first.SopDocumentId != document || first.RequestedBy.Id != id || first.RequestedBy.Name == "" {
		t.Errorf("job = %+v", first)
	}
	if again := expect[api.IntakeJob](owner, owner.send("POST", "/intake-jobs", job(document)), 202); again.Id != first.Id {
		t.Errorf("a repeat made job %s", again.Id)
	}
	owner.key = ""
	owner.fails(owner.send("POST", "/intake-jobs", job(document)), 409, "invalid_state")

	// The queue gets a reference to the file, and nothing that a person wrote.
	requests := owner.requests()
	if len(requests) != 1 {
		t.Fatalf("%d requests", len(requests))
	}
	if strings.Contains(requests[0], "SOP.pdf") || strings.Contains(requests[0], "example.test") {
		t.Errorf("the request holds a name: %s", requests[0])
	}
	var message schema.IntakeJobRequested
	if err := json.Unmarshal([]byte(requests[0]), &message); err != nil {
		t.Fatal(err)
	}
	data := message.Data
	if message.TenantID != c.tenant.String() || data.JobID != first.Id || data.ProcessID != process || data.SopDocumentID != document ||
		data.ContentType != "application/pdf" || data.File.Bucket != "sops" || data.File.Key != c.tenant.String()+"/sops/"+document || len(data.File.Sha256) != 64 {
		t.Errorf("message = %+v", message)
	}
	same := owner.rows(`SELECT (o.payload ->> 'correlationId' = e.correlation_id::text AND o.ordering_key = e.subject_id) || ' ' || e.to_state || ' ' || (e.metadata ->> 'sopDocumentId')
		FROM events.outbox o, events.event_log e WHERE o.subject = 'intake.job.requested' AND e.action = 'job_requested'`)
	if !slices.Equal(same, []string{"true queued " + document}) {
		t.Errorf("event and message = %v", same)
	}

	// A job that ended leaves room for another.
	c.asOwner("UPDATE core.intake_jobs SET state = 'error'")
	if next := expect[api.IntakeJob](owner, owner.send("POST", "/intake-jobs", job(document)), 202); next.Id == first.Id {
		t.Error("the new job is the old one")
	}
}

func TestOnlyACleanDocumentOfTheOwnerMakesAJob(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	second, _ := c.person("second@example.test", "process_owner")
	both, bothID := c.person("both@example.test", "process_owner")
	c.run("INSERT INTO core.role_assignments (tenant_id, id, user_id, role) VALUES ($1, gen_random_uuid(), $2, 'builder')", c.tenant.String(), bothID)
	process := c.process(id)
	idOf := func(path string) string { return strings.TrimPrefix(path, "/sop-documents/") }

	virus, program, pdf := []byte("%PDF-1.7 VIRUS"), []byte("MZ program"), []byte("%PDF-1.7 SYNTHETIC")
	infected, rejected, pending := owner.upload(process, virus, virus), owner.upload(process, program, program), owner.upload(process, pdf, pdf)
	owner.fails(owner.send("POST", infected+"/complete", nil), 422, "file_infected")
	owner.fails(owner.send("POST", rejected+"/complete", nil), 422, "file_type_not_allowed")
	owner.fails(owner.send("POST", "/intake-jobs", job(idOf(infected))), 422, "file_infected")
	owner.fails(owner.send("POST", "/intake-jobs", job(idOf(rejected))), 409, "invalid_state")
	owner.fails(owner.send("POST", "/intake-jobs", job(idOf(pending))), 409, "invalid_state")
	owner.fails(owner.send("POST", "/intake-jobs", job(uuid.New().String())), 422, "validation_failed")
	owner.fails(owner.send("POST", "/intake-jobs", job("wrong")), 422, "validation_failed")

	document := owner.clean(process)
	stranger, _ := newClient(t).person("owner@example.test", "process_owner")
	second.fails(second.send("POST", "/intake-jobs", job(document)), 422, "validation_failed")
	stranger.fails(stranger.send("POST", "/intake-jobs", job(document)), 422, "validation_failed")
	both.fails(both.send("POST", "/intake-jobs", job(document)), 403, "not_allowed")
	owner.key = "none"
	owner.fails(owner.send("POST", "/intake-jobs", job(document)), 400, "bad_request")

	if jobs := owner.rows("SELECT id::text FROM core.intake_jobs"); len(jobs) != 0 || len(owner.requests()) != 0 {
		t.Errorf("%d jobs and %d requests were made", len(jobs), len(owner.requests()))
	}
}

func TestAWorkspaceStartsTwentyJobsADay(t *testing.T) {
	c := newClient(t)
	owner, id := c.person("owner@example.test", "process_owner")
	process := c.process(id)
	var documents []string
	for range 6 {
		documents = append(documents, owner.clean(process))
	}
	// Jobs that ended count too.
	c.run(`INSERT INTO core.intake_jobs (tenant_id, id, process_id, sop_document_id, state, requested_by)
		SELECT $1, gen_random_uuid(), $2, $3, 'error', $4 FROM generate_series(1, 18)`, c.tenant.String(), process, documents[0], id)
	// At once, so that two requests cannot both take the last place.
	statuses := make(chan int, len(documents))
	for _, document := range documents {
		one := owner.browser()
		one.cookies["__Host-sl_access"] = owner.cookies["__Host-sl_access"]
		go func() { statuses <- one.send("POST", "/intake-jobs", job(document)).StatusCode }()
	}
	count := map[int]int{}
	for range documents {
		count[<-statuses]++
	}
	if count[202] != 2 || count[429] != 4 || len(owner.requests()) != 2 {
		t.Errorf("answers = %v, requests = %d", count, len(owner.requests()))
	}
	last := owner.clean(process)
	response := owner.send("POST", "/intake-jobs", job(last))
	if wait, err := strconv.Atoi(response.Header.Get("Retry-After")); err != nil || wait < 23*3600 || wait > 24*3600 {
		t.Errorf("Retry-After = %q", response.Header.Get("Retry-After"))
	}
	owner.fails(response, 429, "rate_limited")
	c.asOwner("UPDATE core.intake_jobs SET created_at = now() - interval '25 hours' WHERE id = (SELECT id FROM core.intake_jobs LIMIT 1)")
	expect[api.IntakeJob](owner, owner.send("POST", "/intake-jobs", job(last)), 202)
}
