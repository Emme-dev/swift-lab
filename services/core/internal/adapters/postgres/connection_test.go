//go:build integration

package postgres

import (
	"os"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
)

// Looks at the connection itself. InTenant always sets a tenant first, which would hide an old one.
func TestTheTenantEndsWithItsTransaction(t *testing.T) {
	database, err := Open(t.Context(), os.Getenv("DATABASE_URL")+"&pool_max_conns=1")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if err := database.InTenant(t.Context(), uuid.New(), func(pgx.Tx) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var left string
	const setting = "SELECT coalesce(current_setting('app.tenant_id', true), '')"
	if err := database.pool.QueryRow(t.Context(), setting).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != "" {
		t.Errorf("the connection still has the tenant %s", left)
	}
}
