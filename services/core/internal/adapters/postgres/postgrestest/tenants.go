//go:build integration

// Package postgrestest helps tests that need the running database.
package postgrestest

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
)

// Open connects as the user that runs the core.
func Open(t *testing.T) *postgres.Database {
	t.Helper()
	database, err := postgres.Open(t.Context(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(database.Close)
	return database
}

// TwoTenants creates two synthetic tenants that differ only in ID and slug, so a leak between them
// always has something to show.
func TwoTenants(t *testing.T, database *postgres.Database) (first, second uuid.UUID) {
	t.Helper()
	return newTenant(t, database), newTenant(t, database)
}

func newTenant(t *testing.T, database *postgres.Database) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	err := database.InTenant(t.Context(), id, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `INSERT INTO core.tenants
				(id, name, slug, industry, country, plan, data_region, monthly_token_budget)
			VALUES ($1, 'SYNTHETIC Trading', $2, 'Trading', 'NG', 'pilot', 'local', 1000000)`,
			id.String(), "synthetic-"+strings.ToLower(rand.Text()))
		return err
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	return id
}
