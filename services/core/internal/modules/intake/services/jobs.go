package services

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/intake/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// Problems with a job.
var (
	ErrNotChecked = errors.New("the document has not been checked yet")
	ErrJobRunning = errors.New("the document already has a job that is working")
)

const (
	mostJobs  = 20
	jobWindow = 24 * time.Hour
)

// JobLimitError says when the workspace can start another job.
type JobLimitError struct{ Wait time.Duration }

func (e *JobLimitError) Error() string { return "the workspace started too many jobs in 24 hours" }

// Job turns a document into a draft.
type Job struct {
	db.AddIntakeJobRow
	RequesterName string
}

// StartJob asks the intelligence service to read a clean document. The job, its event and its message
// are saved together, so a request is never lost and never sent for a job that does not exist.
func (d *Documents) StartJob(ctx context.Context, caller auth.Principal, documentID uuid.UUID) (job Job, err error) {
	tenant, now := caller.TenantID.String(), d.clock.Now()
	err = d.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		queries := db.New(tx)
		row, err := queries.LockSopDocument(ctx, db.LockSopDocumentParams{TenantID: tenant, ID: documentID.String()})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoDocument
		}
		if err != nil {
			return fmt.Errorf("lock document: %w", err)
		}
		department, err := d.processes.OwnedBy(ctx, tx, caller, row.ProcessID)
		if err != nil {
			return err
		}
		document := Document{GetSopDocumentRow: db.GetSopDocumentRow(row), department: department}
		if document.ScanStatus == domain.Pending {
			return ErrNotChecked
		}
		if _, err := result(document); err != nil {
			return err
		}
		if err := d.checkJobLimit(ctx, queries, tenant, now); err != nil {
			return err
		}

		added, err := queries.AddIntakeJob(ctx, db.AddIntakeJobParams{
			TenantID: tenant, ID: uuid.NewV7().String(), ProcessID: document.ProcessID, SopDocumentID: document.ID,
			RequestedBy: caller.UserID.String(), CreatedAt: now,
		})
		if problem, ok := errors.AsType[*pgconn.PgError](err); ok && problem.ConstraintName == "intake_jobs_one_active" {
			return ErrJobRunning
		}
		if err != nil {
			return fmt.Errorf("add job: %w", err)
		}
		people, err := d.people.Staff(ctx, tx, caller.TenantID, added.RequestedBy)
		if err != nil {
			return err
		}
		job = Job{added, people[added.RequestedBy].Name}
		if err := d.recordJob(ctx, tx, caller, job, department); err != nil {
			return err
		}
		return d.request(ctx, tx, caller.TenantID, job, document)
	})
	return job, err
}

func (d *Documents) checkJobLimit(ctx context.Context, queries *db.Queries, tenant string, now time.Time) error {
	if err := queries.LockIntakeJobs(ctx, tenant); err != nil {
		return fmt.Errorf("lock jobs: %w", err)
	}
	recent, err := queries.CountRecentIntakeJobs(ctx, db.CountRecentIntakeJobsParams{TenantID: tenant, Since: now.Add(-jobWindow)})
	if err != nil {
		return fmt.Errorf("count jobs: %w", err)
	}
	if recent.Jobs >= mostJobs {
		return &JobLimitError{max(recent.First.Add(jobWindow).Sub(now), time.Second)}
	}
	return nil
}

func (d *Documents) recordJob(ctx context.Context, tx pgx.Tx, caller auth.Principal, job Job, department string) error {
	return d.events.Record(ctx, tx, caller.TenantID, schema.DomainEventData{
		Action: "job_requested", ActorType: schema.ActorTypePerson, ActorID: &job.RequestedBy, SubjectType: schema.Intake,
		SubjectID: job.ID, ProcessID: &job.ProcessID, DepartmentID: &department, ToState: &job.State,
		Metadata: map[string]*schema.Metadatum{"sopDocumentId": {String: &job.SopDocumentID}},
	})
}

// request holds a reference to the file, never its content or its name.
func (d *Documents) request(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, job Job, document Document) error {
	bucket, err := d.files.Bucket(ports.SOPUploads)
	if err != nil {
		return err
	}
	return d.events.Send(ctx, tx, tenantID, string(schema.TypeIntakeJobRequested), job.ID, schema.IntakeJobRequestedData{
		JobID: job.ID, ProcessID: job.ProcessID, SopDocumentID: document.ID, ContentType: schema.ContentType(document.ContentType),
		File: schema.PurpleFile{Bucket: bucket, Key: document.place(tenantID).Key(), Sha256: hex.EncodeToString(document.Sha256)},
	})
}
