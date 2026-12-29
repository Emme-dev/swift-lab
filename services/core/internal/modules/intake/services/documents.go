// Package services is the public interface of the intake module.
package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/intake/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// Problems with a document. The domain package has the ones about its content.
var (
	ErrNoDocument = errors.New("no such document")
	ErrInfected   = errors.New("the virus scanner found something")
	ErrRefused    = errors.New("the document was refused earlier")
	ErrFinished   = errors.New("the upload is finished")
	ErrIncomplete = errors.New("parts of the file have not arrived")
	// ErrUnavailable means that storage or the scanner did not work. The file is not accepted, and
	// the request can be repeated.
	ErrUnavailable = errors.New("files cannot be stored or checked now")
)

const (
	linkLifetime = 15 * time.Minute
	// Nobody finished the upload in this time. The database function uses the same.
	abandonedAfter = 24 * time.Hour
	// Each check holds one file in memory.
	checksAtOnce = 4
	scanAttempts = 2
	// Removing a refused file goes on when the caller has gone.
	removeTime = 15 * time.Second
)

// Transactions runs work for one tenant.
type Transactions interface {
	InTenant(ctx context.Context, tenantID uuid.UUID, work func(pgx.Tx) error) error
}

// Recorder saves events and messages in the transaction of the change that they belong to.
type Recorder interface {
	Send(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, subject, orderingKey string, data any) error
	Record(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, data schema.DomainEventData) error
}

// Processes is what this module needs from the blueprints module.
type Processes interface {
	// OwnedBy returns the department of a process, or an error unless the caller owns the process.
	OwnedBy(ctx context.Context, tx pgx.Tx, caller auth.Principal, id string) (string, error)
}

// People is what this module needs from the auth module.
type People interface {
	Staff(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, ids ...string) (map[string]auth.StaffMember, error)
}

// Document is an uploaded SOP or pasted text.
type Document struct {
	db.GetSopDocumentRow
	UploaderName string
	department   string
}

func (d Document) place(tenantID uuid.UUID) ports.FilePlace { return placeOf(tenantID, d.ID) }

func placeOf(tenantID uuid.UUID, id string) ports.FilePlace {
	return ports.FilePlace{Area: ports.SOPUploads, TenantID: tenantID.String(), FileID: id}
}

// Documents takes in SOPs.
type Documents struct {
	database  Transactions
	events    Recorder
	processes Processes
	people    People
	files     ports.FileStore
	scanner   ports.FileScanner
	clock     ports.Clock
	logger    *slog.Logger
	checks    chan struct{}
}

// NewDocuments connects the parts.
func NewDocuments(database Transactions, events Recorder, processes Processes, people People, files ports.FileStore, scanner ports.FileScanner, clock ports.Clock, logger *slog.Logger) *Documents {
	return &Documents{database, events, processes, people, files, scanner, clock, logger, make(chan struct{}, checksAtOnce)}
}

// NewFile is a file that a browser wants to send.
type NewFile struct {
	ProcessID, Name, ContentType string
	Size                         int64
	Hash                         []byte
}

// Announce starts an upload. Nothing is sent to storage yet.
func (d *Documents) Announce(ctx context.Context, caller auth.Principal, file NewFile) (Document, error) {
	if err := domain.CheckAnnounced(file.ContentType, file.Size); err != nil {
		return Document{}, err
	}
	if len(file.Hash) != sha256.Size {
		return Document{}, domain.ErrChanged
	}
	return d.add(ctx, caller, file)
}

// Paste stores and checks text at once.
func (d *Documents) Paste(ctx context.Context, caller auth.Principal, processID, name, text string) (Document, error) {
	if err := domain.CheckText(text); err != nil {
		return Document{}, err
	}
	content := []byte(text)
	hash := sha256.Sum256(content)
	document, err := d.add(ctx, caller, NewFile{processID, name, domain.Text, int64(len(content)), hash[:]})
	if err != nil {
		return Document{}, err
	}
	if err := d.files.Save(ctx, document.place(caller.TenantID), domain.Text, content); err != nil {
		return Document{}, unavailable(err)
	}
	return d.judge(ctx, caller, document, content)
}

func (d *Documents) add(ctx context.Context, caller auth.Principal, file NewFile) (document Document, err error) {
	name, err := domain.NormalizeName(file.Name)
	if err != nil {
		return document, err
	}
	err = d.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		department, err := d.processes.OwnedBy(ctx, tx, caller, file.ProcessID)
		if err != nil {
			return err
		}
		id := uuid.NewV7().String()
		row, err := db.New(tx).AddSopDocument(ctx, db.AddSopDocumentParams{
			TenantID: caller.TenantID.String(), ID: id, ProcessID: file.ProcessID, Name: name, StorageKey: placeOf(caller.TenantID, id).Key(),
			ContentType: file.ContentType, SizeBytes: file.Size, Sha256: file.Hash, UploadedBy: caller.UserID.String(),
		})
		if err != nil {
			return fmt.Errorf("add document: %w", err)
		}
		if document, err = d.complete(ctx, tx, caller, db.GetSopDocumentRow(row), department); err != nil {
			return err
		}
		return d.record(ctx, tx, caller, document, "upload_started", nil)
	})
	return document, err
}

// complete adds what other modules know.
func (d *Documents) complete(ctx context.Context, tx pgx.Tx, caller auth.Principal, row db.GetSopDocumentRow, department string) (Document, error) {
	people, err := d.people.Staff(ctx, tx, caller.TenantID, row.UploadedBy)
	if err != nil {
		return Document{}, err
	}
	return Document{row, people[row.UploadedBy].Name, department}, nil
}

// read returns a document of a process that the caller owns.
func (d *Documents) read(ctx context.Context, caller auth.Principal, id uuid.UUID) (document Document, err error) {
	err = d.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		row, err := db.New(tx).GetSopDocument(ctx, db.GetSopDocumentParams{TenantID: caller.TenantID.String(), ID: id.String()})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoDocument
		}
		if err != nil {
			return fmt.Errorf("read document: %w", err)
		}
		department, err := d.processes.OwnedBy(ctx, tx, caller, row.ProcessID)
		if err != nil {
			return err
		}
		document, err = d.complete(ctx, tx, caller, row, department)
		return err
	})
	return document, err
}

// Part is one part of an upload. It has no link when it has arrived.
type Part struct {
	Number int
	Link   string
}

// Links are for the parts that are missing.
type Links struct {
	Parts   []Part
	Expires time.Time
}

// Links lets a browser start or continue an upload.
func (d *Documents) Links(ctx context.Context, caller auth.Principal, id uuid.UUID) (Links, error) {
	document, err := d.read(ctx, caller, id)
	if err != nil {
		return Links{}, err
	}
	if document.ScanStatus != domain.Pending || document.ContentType == domain.Text {
		return Links{}, ErrFinished
	}
	place := document.place(caller.TenantID)
	if document.UploadID == nil {
		if document.UploadID, err = d.startUpload(ctx, caller, document); err != nil {
			return Links{}, err
		}
	}
	sizes, arrived := domain.Parts(document.SizeBytes), map[int]bool{}
	parts, err := d.files.UploadedParts(ctx, place, *document.UploadID)
	if errors.Is(err, ports.ErrNoFile) {
		// The parts were joined, but the check did not finish.
		for i := range sizes {
			arrived[i+1] = true
		}
	} else if err != nil {
		return Links{}, unavailable(err)
	}
	for _, part := range parts {
		arrived[part.Number] = part.Number <= len(sizes) && part.Size == sizes[part.Number-1]
	}
	links := Links{Expires: d.clock.Now().Add(linkLifetime)}
	for i, size := range sizes {
		part := Part{Number: i + 1}
		if !arrived[part.Number] {
			if part.Link, err = d.files.PartLink(ctx, place, *document.UploadID, part.Number, size, linkLifetime); err != nil {
				return Links{}, unavailable(err)
			}
		}
		links.Parts = append(links.Parts, part)
	}
	return links, nil
}

// startUpload opens the upload in storage. If two requests do so at once, both use the first.
func (d *Documents) startUpload(ctx context.Context, caller auth.Principal, document Document) (*string, error) {
	place := document.place(caller.TenantID)
	started, err := d.files.StartUpload(ctx, place, document.ContentType)
	if err != nil {
		return nil, unavailable(err)
	}
	used := &started
	err = d.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		queries, tenant := db.New(tx), caller.TenantID.String()
		row, err := queries.LockSopDocument(ctx, db.LockSopDocumentParams{TenantID: tenant, ID: document.ID})
		if err != nil {
			return fmt.Errorf("lock document: %w", err)
		}
		if row.ScanStatus != domain.Pending {
			return ErrFinished
		}
		if row.UploadID != nil {
			used = row.UploadID
			return nil
		}
		return queries.StartSopUpload(ctx, db.StartSopUploadParams{TenantID: tenant, ID: document.ID, UploadID: started})
	})
	if err != nil || used != &started {
		if err := d.files.CancelUpload(ctx, place, started); err != nil {
			d.logger.WarnContext(ctx, "cancel an upload that is not needed", "error", err)
		}
	}
	return used, err
}

// Finish joins the parts, checks the file and scans it. It is safe to repeat, also at the same time.
func (d *Documents) Finish(ctx context.Context, caller auth.Principal, id uuid.UUID) (Document, error) {
	document, err := d.read(ctx, caller, id)
	if err != nil {
		return Document{}, err
	}
	if document.ScanStatus != domain.Pending {
		return result(document)
	}
	select {
	case d.checks <- struct{}{}:
		defer func() { <-d.checks }()
	case <-ctx.Done():
		return Document{}, unavailable(ctx.Err())
	}
	content, err := d.collect(ctx, caller, document)
	if errors.Is(err, ports.ErrNoFile) {
		// Nothing was sent, or another request settled it a moment ago.
		if document, err = d.read(ctx, caller, id); err != nil {
			return Document{}, err
		}
		if document.ScanStatus == domain.Pending {
			return Document{}, ErrIncomplete
		}
		return result(document)
	}
	if err != nil {
		return Document{}, err
	}
	return d.judge(ctx, caller, document, content)
}

// collect joins the parts if that has not been done, and reads the file.
func (d *Documents) collect(ctx context.Context, caller auth.Principal, document Document) (content []byte, err error) {
	place := document.place(caller.TenantID)
	if document.UploadID != nil {
		parts, err := d.files.UploadedParts(ctx, place, *document.UploadID)
		if err == nil {
			if len(parts) < len(domain.Parts(document.SizeBytes)) {
				return nil, ErrIncomplete
			}
			err = d.files.FinishUpload(ctx, place, *document.UploadID, parts)
		}
		if err != nil && !errors.Is(err, ports.ErrNoFile) {
			return nil, unavailable(err)
		}
	}
	file, err := d.files.Open(ctx, place)
	if errors.Is(err, ports.ErrNoFile) {
		return nil, err
	}
	if err != nil {
		return nil, unavailable(err)
	}
	// One byte more shows that a file is larger than announced.
	content, err = io.ReadAll(io.LimitReader(file, document.SizeBytes+1))
	if err := errors.Join(err, file.Close()); err != nil {
		return nil, unavailable(err)
	}
	return content, nil
}

// judge checks and scans the content, and saves the result.
func (d *Documents) judge(ctx context.Context, caller auth.Principal, document Document, content []byte) (Document, error) {
	status, outcome := domain.Clean, "clean"
	problem := domain.CheckContent(document.ContentType, document.SizeBytes, document.Sha256, content)
	switch {
	case errors.Is(problem, domain.ErrChanged):
		status, outcome = domain.Rejected, "changed"
	case problem != nil:
		status, outcome = domain.Rejected, "wrong_type"
	default:
		infected, err := d.scan(ctx, content)
		if err != nil {
			return Document{}, err
		}
		if infected {
			status, outcome, problem = domain.Infected, "infected", ErrInfected
		}
	}
	settled, first, err := d.settle(ctx, caller, document, status, outcome)
	if err != nil {
		return Document{}, err
	}
	if settled.ScanStatus != domain.Clean {
		d.remove(ctx, caller.TenantID, settled.GetSopDocumentRow)
	}
	if first && problem != nil {
		return Document{}, problem
	}
	return result(settled)
}

// settle saves the result, unless there already is one.
func (d *Documents) settle(ctx context.Context, caller auth.Principal, document Document, status, outcome string) (settled Document, first bool, err error) {
	settled = document
	err = d.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		queries, tenant := db.New(tx), caller.TenantID.String()
		row, err := queries.LockSopDocument(ctx, db.LockSopDocumentParams{TenantID: tenant, ID: document.ID})
		if err != nil {
			return fmt.Errorf("lock document: %w", err)
		}
		settled.GetSopDocumentRow = db.GetSopDocumentRow(row)
		if row.ScanStatus != domain.Pending {
			return nil
		}
		if err := queries.SettleSopDocument(ctx, db.SettleSopDocumentParams{TenantID: tenant, ID: document.ID, ScanStatus: status}); err != nil {
			return fmt.Errorf("save the result of a check: %w", err)
		}
		settled.ScanStatus, first = status, true
		action := "file_accepted"
		if status != domain.Clean {
			action = "file_refused"
		}
		return d.record(ctx, tx, caller, settled, action, &outcome)
	})
	return settled, first, err
}

func (d *Documents) scan(ctx context.Context, content []byte) (bool, error) {
	var problems error
	for range scanAttempts {
		infected, err := d.scanner.IsInfected(ctx, bytes.NewReader(content))
		if err == nil {
			return infected, nil
		}
		if problems = errors.Join(problems, err); ctx.Err() != nil {
			break
		}
	}
	return false, unavailable(problems)
}

// result turns a settled document into an answer. The reason for a refusal is known only the first time.
func result(document Document) (Document, error) {
	switch document.ScanStatus {
	case domain.Clean:
		return document, nil
	case domain.Infected:
		return Document{}, ErrInfected
	default:
		return Document{}, ErrRefused
	}
}

// remove deletes a refused file from storage. If it fails, RemoveUnused tries again later.
func (d *Documents) remove(ctx context.Context, tenantID uuid.UUID, row db.GetSopDocumentRow) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), removeTime)
	defer cancel()
	if err := d.deleteFile(ctx, tenantID, row); err != nil {
		d.logger.WarnContext(ctx, "a refused file is still in storage", "document_id", row.ID, "error", err)
	}
}

func (d *Documents) deleteFile(ctx context.Context, tenantID uuid.UUID, row db.GetSopDocumentRow) error {
	place := placeOf(tenantID, row.ID)
	if row.UploadID != nil {
		if err := d.files.CancelUpload(ctx, place, *row.UploadID); err != nil {
			return err
		}
	}
	if err := d.files.Delete(ctx, place); err != nil {
		return err
	}
	return d.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return db.New(tx).ForgetSopFile(ctx, db.ForgetSopFileParams{TenantID: tenantID.String(), ID: row.ID})
	})
}

func (d *Documents) record(ctx context.Context, tx pgx.Tx, caller auth.Principal, document Document, action string, outcome *string) error {
	actor := caller.UserID.String()
	return d.events.Record(ctx, tx, caller.TenantID, schema.DomainEventData{
		Action: action, ActorType: schema.ActorTypePerson, ActorID: &actor, SubjectType: schema.Intake, SubjectID: document.ID,
		ProcessID: &document.ProcessID, DepartmentID: &document.department, Outcome: outcome,
	})
}

func unavailable(err error) error { return fmt.Errorf("%w: %w", ErrUnavailable, err) }
