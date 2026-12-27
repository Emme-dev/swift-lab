//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/postgrestest"
)

// PostgreSQL uses this code for a missing right and for a row that breaks a policy.
const refused = "42501"

func isRefused(err error) bool { return hasCode(err, refused) }

func hasCode(err error, code string) bool {
	var problem *pgconn.PgError
	return errors.As(err, &problem) && problem.Code == code
}

type querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func tenantIDs(t *testing.T, on querier) []string {
	t.Helper()
	rows, err := on.Query(t.Context(), "SELECT id::text FROM core.tenants")
	if err != nil {
		t.Fatalf("read tenants: %v", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("read tenants: %v", err)
	}
	return ids
}

func TestATenantReachesOnlyItsOwnRow(t *testing.T) {
	database := postgrestest.Open(t)
	first, second := postgrestest.TwoTenants(t, database)
	inFirst := func(work func(pgx.Tx) error) error { return database.InTenant(t.Context(), first, work) }

	err := inFirst(func(tx pgx.Tx) error {
		if got := tenantIDs(t, tx); !slices.Equal(got, []string{first.String()}) {
			t.Errorf("visible tenants = %v, want only %s", got, first)
		}
		result, err := tx.Exec(t.Context(), "UPDATE core.tenants SET name = 'changed' WHERE id = $1", second.String())
		if err == nil && result.RowsAffected() != 0 {
			t.Error("the other tenant's row was changed")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	for name, statement := range map[string]string{
		"add a row for another tenant": `INSERT INTO core.tenants
			(id, name, slug, industry, country, plan, data_region, monthly_token_budget)
			VALUES (gen_random_uuid(), 'SYNTHETIC', 'synthetic-' || left(gen_random_uuid()::text, 8), 'x', 'NG', 'pilot', 'local', 0)`,
		"move its row to another tenant": "UPDATE core.tenants SET id = gen_random_uuid()",
		"delete a row":                   "DELETE FROM core.tenants",
		"switch off the policy":          "ALTER TABLE core.tenants DISABLE ROW LEVEL SECURITY",
	} {
		err := inFirst(func(tx pgx.Tx) error {
			_, err := tx.Exec(t.Context(), statement)
			return err
		})
		if !isRefused(err) {
			t.Errorf("a tenant could %s: %v", name, err)
		}
	}
}

// The table's owner runs migrations, and must be bound by the policy as well.
func TestNothingIsVisibleWithoutATenant(t *testing.T) {
	postgrestest.TwoTenants(t, postgrestest.Open(t))
	for user, url := range map[string]string{
		"service": os.Getenv("DATABASE_URL"),
		"owner":   os.Getenv("OWNER_DATABASE_URL"),
	} {
		conn, err := pgx.Connect(t.Context(), url)
		if err != nil {
			t.Fatalf("connect as %s: %v", user, err)
		}
		defer conn.Close(context.Background())
		if got := tenantIDs(t, conn); len(got) != 0 {
			t.Errorf("%s sees %d tenants without setting one", user, len(got))
		}
		_, err = conn.Exec(t.Context(), `INSERT INTO core.tenants
			(id, name, slug, industry, country, plan, data_region, monthly_token_budget)
			VALUES (gen_random_uuid(), 'SYNTHETIC', 'synthetic-' || left(gen_random_uuid()::text, 8), 'x', 'NG', 'pilot', 'local', 0)`)
		if !isRefused(err) {
			t.Errorf("%s could add a tenant without setting one: %v", user, err)
		}
	}
}

func TestWorkspaceAddress(t *testing.T) {
	const breaksCheck = "23514"
	database := postgrestest.Open(t)
	tenant, _ := postgrestest.TwoTenants(t, database)
	undo := errors.New("undo")
	change := func(slug string) error {
		err := database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), "UPDATE core.tenants SET slug = $1", slug); err != nil {
				return err
			}
			return undo // Leaves the address free for the next run.
		})
		if errors.Is(err, undo) {
			return nil
		}
		return err
	}

	for _, slug := range []string{"abc", "a-1", "247", "admin-team", strings.Repeat("a", 40)} {
		if err := change(slug); err != nil {
			t.Errorf("%q was refused: %v", slug, err)
		}
	}
	for _, slug := range []string{
		"", "ab", strings.Repeat("a", 41), "Abc", "a_b", "a b", "a.b", "é-shop", "abc\n",
		"-abc", "abc-", "a--b", "---",
		"admin", "api", "app", "www", "support", "status", "docs",
	} {
		if err := change(slug); !hasCode(err, breaksCheck) {
			t.Errorf("%q was not refused: %v", slug, err)
		}
	}
}

func TestInTenantNeedsATenant(t *testing.T) {
	err := postgrestest.Open(t).InTenant(t.Context(), uuid.Nil(), func(pgx.Tx) error {
		t.Error("the work ran without a tenant")
		return nil
	})
	if !errors.Is(err, postgres.ErrNoTenant) {
		t.Errorf("error = %v", err)
	}
}

func TestFailedWorkSavesNothing(t *testing.T) {
	database := postgrestest.Open(t)
	tenant, _ := postgrestest.TwoTenants(t, database)
	rename := func(tx pgx.Tx) {
		if _, err := tx.Exec(t.Context(), "UPDATE core.tenants SET name = 'changed'"); err != nil {
			t.Fatalf("rename: %v", err)
		}
	}

	failure := errors.New("synthetic failure")
	err := database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
		rename(tx)
		return failure
	})
	if !errors.Is(err, failure) {
		t.Errorf("error = %v, want the work's own error", err)
	}
	func() {
		defer func() { _ = recover() }()
		_ = database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
			rename(tx)
			panic("synthetic panic")
		})
	}()

	err = database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(t.Context(), "SELECT name FROM core.tenants").Scan(&name); err != nil {
			return err
		}
		if name != "SYNTHETIC Trading" {
			t.Errorf("name = %q after work that failed", name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Many tenants share few connections, which is when a tenant left behind would show.
func TestReusedConnectionsKeepNoTenant(t *testing.T) {
	database := postgrestest.Open(t)
	first, second := postgrestest.TwoTenants(t, database)
	results := make(chan error, 200)
	for i := range cap(results) {
		tenant := first
		if i%2 == 1 {
			tenant = second
		}
		go func() {
			results <- database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
				var ids []string
				if err := tx.QueryRow(t.Context(), "SELECT array_agg(id::text) FROM core.tenants").Scan(&ids); err != nil {
					return err
				}
				if !slices.Equal(ids, []string{tenant.String()}) {
					return errors.New("another tenant's row was visible")
				}
				return nil
			})
		}()
	}
	for range cap(results) {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
}
