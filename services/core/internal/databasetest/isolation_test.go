//go:build integration

package databasetest

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Adds one row for the tenant $1 to each table with tenant data. A new table needs an entry here, or
// the build fails. Keep them in an order that foreign keys allow.
var sampleRows = []struct{ table, insert string }{
	{"core.tenants", `INSERT INTO core.tenants
		(id, name, slug, industry, country, plan, data_region, monthly_token_budget)
		VALUES ($1::text::uuid, 'SYNTHETIC', 'synthetic-' || left(gen_random_uuid()::text, 8), 'x', 'NG', 'pilot', 'local', 0)`},
	{"core.departments", `INSERT INTO core.departments (tenant_id, id, name)
		VALUES ($1::text::uuid, gen_random_uuid(), gen_random_uuid()::text)`},
	{"core.users", `INSERT INTO core.users (tenant_id, id, kind, email, name)
		VALUES ($1::text::uuid, gen_random_uuid(), 'staff', gen_random_uuid() || '@example.test', 'SYNTHETIC')`},
	{"core.role_assignments", `INSERT INTO core.role_assignments (tenant_id, id, user_id, role)
		VALUES ($1::text::uuid, gen_random_uuid(), (SELECT id FROM core.users LIMIT 1), 'staff')`},
	{"core.one_time_tokens", `INSERT INTO core.one_time_tokens (tenant_id, id, user_id, purpose, token_hash, expires_at)
		VALUES ($1::text::uuid, gen_random_uuid(), (SELECT id FROM core.users LIMIT 1), 'invitation',
			sha256(gen_random_uuid()::text::bytea), now())`},
	{"core.sessions", `INSERT INTO core.sessions
		(tenant_id, id, user_id, access_hash, access_expires_at, refresh_hash, last_seen_at, expires_at)
		VALUES ($1::text::uuid, gen_random_uuid(), (SELECT id FROM core.users LIMIT 1),
			sha256(gen_random_uuid()::text::bytea), now(), sha256(gen_random_uuid()::text::bytea), now(), now())`},
	{"core.recovery_codes", `INSERT INTO core.recovery_codes (tenant_id, id, user_id, code_hash)
		VALUES ($1::text::uuid, gen_random_uuid(), (SELECT id FROM core.users LIMIT 1), sha256(gen_random_uuid()::text::bytea))`},
	{"core.external_identities", `INSERT INTO core.external_identities (tenant_id, id, user_id, provider, subject)
		VALUES ($1::text::uuid, gen_random_uuid(), (SELECT id FROM core.users LIMIT 1), 'google', gen_random_uuid()::text)`},
	{"core.processes", `INSERT INTO core.processes (tenant_id, id, department_id, name, owner_user_id, record_prefix)
		VALUES ($1::text::uuid, gen_random_uuid(), (SELECT id FROM core.departments LIMIT 1), gen_random_uuid()::text,
			(SELECT id FROM core.users LIMIT 1), 'SYN')`},
	{"core.sop_documents", `INSERT INTO core.sop_documents
		(tenant_id, id, process_id, name, storage_key, content_type, size_bytes, sha256, uploaded_by)
		SELECT $1::text::uuid, id, (SELECT id FROM core.processes LIMIT 1), 'SYNTHETIC', $1::text || '/sops/' || id, 'text/plain', 1,
			sha256('x'), (SELECT id FROM core.users LIMIT 1) FROM (SELECT gen_random_uuid() AS id) AS new`},
	{"core.intake_jobs", `INSERT INTO core.intake_jobs (tenant_id, id, process_id, sop_document_id, state, requested_by)
		SELECT $1::text::uuid, gen_random_uuid(), (SELECT id FROM core.processes LIMIT 1), (SELECT id FROM core.sop_documents LIMIT 1),
			'error', (SELECT id FROM core.users LIMIT 1)`},
	{"core.idempotency_keys", `INSERT INTO core.idempotency_keys (tenant_id, id, actor_id, idempotency_key, request_hash, expires_at)
		VALUES ($1::text::uuid, gen_random_uuid(), gen_random_uuid(), 'synthetic', sha256(gen_random_uuid()::text::bytea), now())`},
	{"events.event_log", `INSERT INTO events.event_log
		(tenant_id, id, recorded_at, subject_type, subject_id, actor_type, action, correlation_id, is_test, metadata)
		VALUES ($1::text::uuid, gen_random_uuid(), now(), 'tenant', gen_random_uuid(), 'system', 'created',
			gen_random_uuid(), true, '{}')`},
	{"events.outbox", `INSERT INTO events.outbox (tenant_id, id, subject, ordering_key, payload)
		SELECT $1::text::uuid, id, 'synthetic', id,
			jsonb_build_object('id', id, 'tenantId', $1::text, 'type', 'synthetic')
		FROM (SELECT gen_random_uuid() AS id) AS message`},
}

const (
	noRight      = "42501"
	eventIsFixed = "23001"
)

func isRefused(err error) bool {
	var problem *pgconn.PgError
	return errors.As(err, &problem) && (problem.Code == noRight || problem.Code == eventIsFixed)
}

// The user that runs the service of a schema.
func serviceOf(table string) string {
	schema, _, _ := strings.Cut(table, ".")
	return map[string]string{
		"core": "core", "events": "core", "intel": "intelligence", "analytics": "intelligence", "payments": "payments",
	}[schema]
}

func tenantColumn(table string) string {
	if table == "core.tenants" {
		return "id"
	}
	return "tenant_id"
}

// Runs one statement for a tenant and undoes it, unless keep is set.
func try(t *testing.T, conn *pgx.Conn, tenant, statement string, keep bool, arguments ...any) (int64, error) {
	t.Helper()
	tx, err := conn.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), "SELECT set_config('app.tenant_id', $1, true)", tenant); err != nil {
		t.Fatalf("set tenant: %v", err)
	}
	result, err := tx.Exec(t.Context(), statement, arguments...)
	if err == nil && keep {
		err = tx.Commit(t.Context())
	}
	return result.RowsAffected(), err
}

func TestEveryTenantTableHasASampleRow(t *testing.T) {
	var sampled []string
	for _, row := range sampleRows {
		sampled = append(sampled, row.table)
	}
	slices.Sort(sampled)
	tables := query[[]string](t, openDatabase(t, "core"), `SELECT array_agg(name ORDER BY name) FROM (
		SELECT oid::regclass::text AS name FROM pg_class
		WHERE relkind IN ('r', 'p') AND NOT relispartition AND `+ourSchemas+`) AS tables
		WHERE name <> ALL($1)`, platformTables)
	if !slices.Equal(sampled, tables) {
		t.Errorf("sample rows for %v, but the tables with tenant data are %v", sampled, tables)
	}
}

func TestNoTenantReachesAnothersRowsInAnyTable(t *testing.T) {
	first, second := uuid.NewV7().String(), uuid.NewV7().String()
	for _, row := range sampleRows {
		for _, tenant := range []string{first, second} {
			if _, err := try(t, openDatabase(t, serviceOf(row.table)), tenant, row.insert, true, tenant); err != nil {
				t.Fatalf("%s: add a row: %v", row.table, err)
			}
		}
	}

	for _, row := range sampleRows {
		key := tenantColumn(row.table)
		service := serviceOf(row.table)
		for _, user := range []string{service, service + "_owner"} {
			conn := openDatabase(t, user)
			// A column that this user may change, so that only the policy is in the way.
			column := query[string](t, conn, `SELECT coalesce(min(attname) FILTER (WHERE has_column_privilege(attrelid, attnum, 'UPDATE')), min(attname))
				FROM pg_attribute WHERE attrelid = $1::text::regclass AND attnum > 0 AND NOT attisdropped`, row.table)

			for name, tenant := range map[string]string{"another tenant": first, "no tenant": ""} {
				at := row.table + ": " + user + " with " + name
				reads := func(whose string) int64 {
					rows, err := try(t, conn, tenant, "SELECT FROM "+row.table+" WHERE "+key+" = $1::text::uuid", false, whose)
					if err != nil {
						t.Fatalf("%s: read: %v", at, err)
					}
					return rows
				}
				if got := reads(second); got != 0 {
					t.Errorf("%s reads %d rows", at, got)
				}
				want := int64(0)
				if tenant == first {
					want = 1
				}
				if got := reads(first); got != want {
					t.Errorf("%s sees %d rows of the first tenant, want %d", at, got, want)
				}

				for what, statement := range map[string]string{
					"changed": "UPDATE " + row.table + " SET " + column + " = " + column + " WHERE " + key + " = $1::text::uuid",
					"deleted": "DELETE FROM " + row.table + " WHERE " + key + " = $1::text::uuid",
				} {
					if rows, err := try(t, conn, tenant, statement, false, second); rows != 0 || err != nil && !isRefused(err) {
						t.Errorf("%s %s %d rows: %v", at, what, rows, err)
					}
				}
				if _, err := try(t, conn, tenant, row.insert, false, second); !isRefused(err) {
					t.Errorf("%s could add a row: %v", at, err)
				}
			}
			move := "UPDATE " + row.table + " SET " + key + " = $1::text::uuid"
			if _, err := try(t, conn, first, move, false, second); !isRefused(err) {
				t.Errorf("%s: %s could move a row to another tenant: %v", row.table, user, err)
			}
		}
	}
}
