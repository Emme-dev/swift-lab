//go:build integration

// Package databasetest checks every schema, table and database user, for all services at once. Start it
// with "npm run test:database".
package databasetest

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Each user that can sign in, with the schemas it owns and the ones it may use.
var databaseUsers = map[string]struct{ owns, uses []string }{
	"core_owner":         {owns: []string{"core", "events"}},
	"core":               {uses: []string{"core", "events"}},
	"intelligence_owner": {owns: []string{"intel", "analytics"}, uses: []string{"public"}},
	"intelligence":       {uses: []string{"intel", "analytics", "public"}},
	"payments_owner":     {owns: []string{"payments"}},
	"payments":           {uses: []string{"payments"}},
}

func signIn(t *testing.T, user, password string) (*pgx.Conn, error) {
	t.Helper()
	config, err := pgx.ParseConfig("postgres://postgres:5432/swiftlab?sslmode=disable")
	if err != nil {
		t.Fatalf("parse address: %v", err)
	}
	config.User, config.Password = user, password
	conn, err := pgx.ConnectConfig(t.Context(), config)
	if err == nil {
		t.Cleanup(func() { _ = conn.Close(context.Background()) })
	}
	return conn, err
}

func openDatabase(t *testing.T, user string) *pgx.Conn {
	t.Helper()
	conn, err := signIn(t, "swiftlab_"+user, os.Getenv("DB_"+strings.ToUpper(user)+"_PASSWORD"))
	if err != nil {
		t.Fatalf("sign in as %s: %v", user, err)
	}
	return conn
}

func query[T any](t *testing.T, conn *pgx.Conn, sql string, arguments ...any) T {
	t.Helper()
	var value T
	if err := conn.QueryRow(t.Context(), sql, arguments...).Scan(&value); err != nil {
		t.Fatalf("query: %v", err)
	}
	return value
}

func TestDatabaseNeedsTheRightPassword(t *testing.T) {
	names := []string{"postgres"}
	for user := range databaseUsers {
		names = append(names, "swiftlab_"+user)
	}
	for _, name := range names {
		for _, password := range []string{"", "wrong"} {
			if _, err := signIn(t, name, password); err == nil {
				t.Errorf("%s signed in with the password %q", name, password)
			}
		}
	}
	// One service's password must not open another service's user.
	if _, err := signIn(t, "swiftlab_payments", os.Getenv("DB_INTELLIGENCE_PASSWORD")); err == nil {
		t.Error("intelligence's password opens the payments user")
	}
}

func TestDatabaseUsersReachOnlyTheirSchemas(t *testing.T) {
	for user, may := range databaseUsers {
		conn := openDatabase(t, user)
		for _, schema := range []string{"core", "events", "intel", "analytics", "payments", "public"} {
			owns := slices.Contains(may.owns, schema)
			uses := owns || slices.Contains(may.uses, schema)
			for right, want := range map[string]bool{"USAGE": uses, "CREATE": owns} {
				if got := query[bool](t, conn, "SELECT has_schema_privilege($1, $2)", schema, right); got != want {
					t.Errorf("%s: %s on %s = %t, want %t", user, right, schema, got, want)
				}
			}
		}
		if query[bool](t, conn, "SELECT has_database_privilege(current_database(), 'CREATE, TEMPORARY')") {
			t.Errorf("%s may create schemas or temporary tables", user)
		}
	}
}

func TestNoUserCanBypassIsolation(t *testing.T) {
	conn := openDatabase(t, "core")
	unsafe := query[[]string](t, conn, `SELECT coalesce(array_agg(rolname::text), '{}') FROM pg_roles
		WHERE rolname LIKE 'swiftlab%' AND (rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb OR rolreplication)`)
	if len(unsafe) > 0 {
		t.Errorf("users with too many rights: %v", unsafe)
	}
	signsIn := query[[]string](t, conn, `SELECT array_agg(rolname::text) FROM pg_roles
		WHERE rolname LIKE 'swiftlab%' AND rolcanlogin`)
	if len(signsIn) != len(databaseUsers) {
		t.Errorf("users that can sign in: %v", signsIn)
	}
	// Exactly these switches are possible, and none passes on its rights without a switch.
	memberships := query[[]string](t, conn, `SELECT array_agg(member::regrole || ' to ' || roleid::regrole ||
			CASE WHEN inherit_option OR admin_option THEN ' (too wide)' ELSE '' END ORDER BY 1)
		FROM pg_auth_members WHERE roleid::regrole::text LIKE 'swiftlab%' OR member::regrole::text LIKE 'swiftlab%'`)
	want := []string{
		"swiftlab_core to swiftlab_core_dispatch",
		"swiftlab_core_owner to swiftlab_core_finder",
		"swiftlab_payments to swiftlab_payments_dispatch",
		"swiftlab_payments_owner to swiftlab_payments_finder",
	}
	slices.Sort(memberships)
	if !slices.Equal(memberships, want) {
		t.Errorf("memberships = %v, want %v", memberships, want)
	}
}

func TestMigrationsAreInPlace(t *testing.T) {
	for user, schema := range map[string]string{"core": "core", "intelligence": "intel", "payments": "payments"} {
		conn := openDatabase(t, user)
		tenant := fmt.Sprintf("SELECT coalesce(%s.current_tenant_id()::text, 'none')", schema)
		if got := query[string](t, conn, tenant); got != "none" {
			t.Errorf("%s: tenant before it is set = %s", user, got)
		}
		const id = "0198a000-0000-7000-8000-000000000001"
		tx, err := conn.Begin(t.Context())
		if err != nil {
			t.Fatalf("begin: %v", err)
		}
		query[string](t, conn, "SELECT set_config('app.tenant_id', $1, true)", id)
		if got := query[string](t, conn, tenant); got != id {
			t.Errorf("%s: tenant = %s, want %s", user, got, id)
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatalf("commit: %v", err)
		}
		if got := query[string](t, conn, tenant); got != "none" {
			t.Errorf("%s: the tenant outlived its transaction: %s", user, got)
		}
		_, err = conn.Exec(t.Context(), fmt.Sprintf("CREATE TABLE %s.synthetic (id uuid)", schema))
		if err == nil {
			t.Errorf("%s, a running service, created a table", user)
		}
	}
}
