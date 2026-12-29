package services

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/intake/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

const (
	unusedInterval = time.Hour
	unusedTimeout  = 10 * time.Minute
	unusedAtOnce   = 100
)

// Finder looks across tenants, and returns IDs only.
type Finder interface {
	FindUnusedSOPFiles(ctx context.Context, most int) ([]db.FindUnusedSopFilesRow, error)
}

// KeepStorageTidy removes unused files now and once an hour, until the context ends.
func (d *Documents) KeepStorageTidy(ctx context.Context, finder Finder) {
	for {
		attempt, cancel := context.WithTimeout(ctx, unusedTimeout)
		err := d.RemoveUnused(attempt, finder)
		cancel()
		if err != nil && ctx.Err() == nil {
			d.logger.ErrorContext(ctx, "remove unused files", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(unusedInterval):
		}
	}
}

// RemoveUnused deletes refused files that are still in storage, and uploads that nobody finished.
// Files that cannot be removed now are found again next time.
func (d *Documents) RemoveUnused(ctx context.Context, finder Finder) error {
	found, err := finder.FindUnusedSOPFiles(ctx, unusedAtOnce)
	if err != nil {
		return err
	}
	var problems error
	for _, one := range found {
		if err := d.removeUnused(platform.WithCorrelationID(ctx, uuid.New().String()), one); err != nil {
			problems = errors.Join(problems, fmt.Errorf("document %s: %w", one.ID, err))
		}
	}
	return problems
}

func (d *Documents) removeUnused(ctx context.Context, found db.FindUnusedSopFilesRow) error {
	tenantID, err := uuid.Parse(found.TenantID)
	if err != nil {
		return err
	}
	var row db.GetSopDocumentRow
	// The result comes first, so that a check that is still running cannot accept a deleted file.
	err = d.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		queries := db.New(tx)
		locked, err := queries.LockSopDocument(ctx, db.LockSopDocumentParams{TenantID: found.TenantID, ID: found.ID})
		if err != nil {
			return fmt.Errorf("lock document: %w", err)
		}
		row = db.GetSopDocumentRow(locked)
		if row.ScanStatus != domain.Pending || d.clock.Now().Sub(row.CreatedAt) < abandonedAfter {
			return nil
		}
		if err := queries.SettleSopDocument(ctx, db.SettleSopDocumentParams{TenantID: found.TenantID, ID: found.ID, ScanStatus: domain.Rejected}); err != nil {
			return fmt.Errorf("give up an upload: %w", err)
		}
		row.ScanStatus = domain.Rejected
		outcome := "abandoned"
		return d.events.Record(ctx, tx, tenantID, schema.DomainEventData{
			Action: "file_refused", ActorType: schema.System, SubjectType: schema.Intake, SubjectID: row.ID,
			ProcessID: &row.ProcessID, Outcome: &outcome,
		})
	})
	if err != nil || row.ScanStatus != domain.Infected && row.ScanStatus != domain.Rejected {
		return err
	}
	return d.deleteFile(ctx, tenantID, row)
}
