// Package postgres gives the core its only access to the database.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
)

// ErrNoTenant means that work was started without a tenant.
var ErrNoTenant = errors.New("no tenant given")

// Database offers no way to reach a tenant's data outside that tenant's transaction.
type Database struct{ pool *pgxpool.Pool }

// Open connects, and fails when the database does not answer.
func Open(ctx context.Context, url string) (*Database, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("configure database connection: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return &Database{pool: pool}, nil
}

// Ping reports whether the database answers.
func (d *Database) Ping(ctx context.Context) error { return d.pool.Ping(ctx) }

// Close waits for running work, then closes every connection.
func (d *Database) Close() { d.pool.Close() }

// PrepareEventPartitions creates the event log's partitions for the coming months. It is safe to repeat.
func (d *Database) PrepareEventPartitions(ctx context.Context) error {
	return db.New(d.pool).PrepareEventPartitions(ctx)
}

// FindTenant returns the ID of the workspace with this address, or false. It is the only way to
// learn a tenant before anything is verified, and it returns nothing but the ID.
func (d *Database) FindTenant(ctx context.Context, address string) (uuid.UUID, bool, error) {
	var found string
	err := pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) (err error) {
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE swiftlab_core_dispatch"); err != nil {
			return fmt.Errorf("switch to the dispatch user: %w", err)
		}
		found, err = db.New(tx).FindTenantBySlug(ctx, address)
		return err
	})
	if err != nil {
		return uuid.Nil(), false, fmt.Errorf("find workspace: %w", err)
	}
	if found == "" {
		return uuid.Nil(), false, nil
	}
	id, err := uuid.Parse(found)
	return id, err == nil, err
}

// FindUnusedSOPFiles returns the IDs of refused files that are still in storage, and of uploads that
// nobody finished within 24 hours, for all tenants.
func (d *Database) FindUnusedSOPFiles(ctx context.Context, most int) (found []db.FindUnusedSopFilesRow, err error) {
	err = pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) (err error) {
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE swiftlab_core_dispatch"); err != nil {
			return fmt.Errorf("switch to the dispatch user: %w", err)
		}
		found, err = db.New(tx).FindUnusedSopFiles(ctx, int32(most))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("find unused SOP files: %w", err)
	}
	return found, nil
}

// InTenant runs work in one transaction that sees only this tenant's rows. It saves everything when
// work succeeds, and nothing when work returns an error or panics. The tenant ID must come from a
// verified session, token or message, never from a value that the caller chose.
func (d *Database) InTenant(ctx context.Context, tenantID uuid.UUID, work func(pgx.Tx) error) error {
	if tenantID == uuid.Nil() {
		return ErrNoTenant
	}
	return pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) error {
		// "true" ends the setting with the transaction, so a reused connection does not keep it.
		if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenantID.String()); err != nil {
			return fmt.Errorf("set tenant: %w", err)
		}
		return work(tx)
	})
}
