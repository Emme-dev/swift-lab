//go:build integration

package databasetest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// The lists below repeat docs/DATABASE.md sections 2 to 4. Anything in the database that is not on
// them fails the build, so a new table, right or function is always a visible decision.

// Tables without tenant data. The migration tools keep their version in these.
var platformTables = []string{"core.schema_migrations", "intel.alembic_version", "payments.schema_migrations"}

// The only policies besides tenant_isolation (DB-19).
var finderPolicies = map[string]string{
	"events.outbox":      "find_unpublished PERMISSIVE SELECT {swiftlab_core_finder} USING ((published_at IS NULL) AND (failed_at IS NULL)) CHECK none",
	"core.sop_documents": "find_unused_sop_files PERMISSIVE SELECT {swiftlab_core_finder} USING ((file_deleted_at IS NULL) AND (scan_status <> 'clean'::text)) CHECK none",
	"core.tenants":       "find_tenant_by_slug PERMISSIVE SELECT {swiftlab_core_finder} USING (status <> 'suspended'::text) CHECK none",
}

// Every right that a user has on a table it does not own.
var tableRights = []string{
	"swiftlab_core INSERT core.departments",
	"swiftlab_core SELECT core.departments",
	"swiftlab_core UPDATE core.departments",
	"swiftlab_core INSERT core.users",
	"swiftlab_core SELECT core.users",
	"swiftlab_core UPDATE core.users",
	"swiftlab_core DELETE core.role_assignments",
	"swiftlab_core INSERT core.role_assignments",
	"swiftlab_core SELECT core.role_assignments",
	"swiftlab_core INSERT core.one_time_tokens",
	"swiftlab_core SELECT core.one_time_tokens",
	"swiftlab_core UPDATE(expires_at,updated_at,used_at) core.one_time_tokens",
	"swiftlab_core INSERT core.sessions",
	"swiftlab_core SELECT core.sessions",
	"swiftlab_core UPDATE core.sessions",
	"swiftlab_core DELETE core.recovery_codes",
	"swiftlab_core INSERT core.recovery_codes",
	"swiftlab_core SELECT core.recovery_codes",
	"swiftlab_core UPDATE(updated_at,used_at) core.recovery_codes",
	"swiftlab_core INSERT core.external_identities",
	"swiftlab_core SELECT core.external_identities",
	"swiftlab_core INSERT core.processes",
	"swiftlab_core SELECT core.processes",
	"swiftlab_core UPDATE core.processes",
	"swiftlab_core INSERT core.intake_jobs",
	"swiftlab_core SELECT core.intake_jobs",
	"swiftlab_core INSERT core.sop_documents",
	"swiftlab_core SELECT core.sop_documents",
	"swiftlab_core UPDATE(file_deleted_at,scan_status,updated_at,upload_id) core.sop_documents",
	"swiftlab_core_finder SELECT(created_at,file_deleted_at,id,scan_status,tenant_id) core.sop_documents",
	"swiftlab_core DELETE core.idempotency_keys",
	"swiftlab_core INSERT core.idempotency_keys",
	"swiftlab_core SELECT core.idempotency_keys",
	"swiftlab_core UPDATE(response_body,response_status,updated_at) core.idempotency_keys",
	"swiftlab_core INSERT core.tenants",
	"swiftlab_core INSERT events.event_log",
	"swiftlab_core INSERT events.outbox",
	"swiftlab_core SELECT core.tenants",
	"swiftlab_core SELECT events.event_log",
	"swiftlab_core SELECT events.outbox",
	"swiftlab_core UPDATE core.tenants",
	"swiftlab_core UPDATE(attempts,failed_at,next_attempt_at,published_at,updated_at) events.outbox",
	"swiftlab_core_finder SELECT(failed_at,id,next_attempt_at,published_at,tenant_id) events.outbox",
	"swiftlab_core_finder SELECT(id,slug,status) core.tenants",
}

// Functions that run with the rights of their owner, and who may run them.
var definerFunctions = []string{
	"core.find_tenant_by_slug(text) as swiftlab_core_finder for swiftlab_core_dispatch",
	"core.find_unused_sop_files(integer) as swiftlab_core_finder for swiftlab_core_dispatch",
	"events.find_unpublished(integer) as swiftlab_core_finder for swiftlab_core_dispatch",
	"events.prepare_event_partitions() as swiftlab_core_owner for swiftlab_core",
}

const ourSchemas = `relnamespace IN (SELECT oid FROM pg_namespace
	WHERE nspname !~ '^pg_' AND nspname <> 'information_schema')`

func list(t *testing.T, tx pgx.Tx, sql string, arguments ...any) []string {
	t.Helper()
	rows, err := tx.Query(t.Context(), sql, arguments...)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	values, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	return values
}

func compare(what string, got, want []string) (problems []string) {
	for _, one := range got {
		if !slices.Contains(want, one) {
			problems = append(problems, fmt.Sprintf("%s not on the list: %s", what, one))
		}
	}
	for _, one := range want {
		if !slices.Contains(got, one) {
			problems = append(problems, fmt.Sprintf("%s missing: %s", what, one))
		}
	}
	return problems
}

func tableProblems(t *testing.T, tx pgx.Tx) (problems []string) {
	t.Helper()
	rows, err := tx.Query(t.Context(), `SELECT oid::regclass::text, relkind::text, relispartition,
			relrowsecurity AND relforcerowsecurity,
			relowner = (SELECT nspowner FROM pg_namespace WHERE oid = relnamespace),
			ARRAY(SELECT format('%s %s %s %s USING %s CHECK %s', policyname, permissive, cmd, roles, qual, coalesce(with_check, 'none'))
				FROM pg_policies WHERE schemaname = relnamespace::regnamespace::text AND tablename = relname ORDER BY policyname)
		FROM pg_class WHERE relkind IN ('r', 'p', 'v', 'm', 'f') AND `+ourSchemas)
	if err != nil {
		t.Fatalf("read tables: %v", err)
	}
	var name, kind string
	var isPartition, isForced, hasRightOwner bool
	var policies []string
	_, err = pgx.ForEachRow(rows, []any{&name, &kind, &isPartition, &isForced, &hasRightOwner, &policies}, func() error {
		report := func(problem string) { problems = append(problems, name+": "+problem) }
		if !hasRightOwner {
			report("does not belong to the owner of its schema")
		}
		switch {
		case kind != "r" && kind != "p":
			report("only tables are expected")
			return nil
		case slices.Contains(platformTables, name):
			return nil
		case !isForced:
			report("row-level security is not switched on and forced")
		}
		var want []string
		if !isPartition { // Nobody may read a partition directly, so it has no policy.
			schema, _, _ := strings.Cut(name, ".")
			if schema == "events" {
				schema = "core"
			}
			rule := fmt.Sprintf("(%s = %s.current_tenant_id())", tenantColumn(name), schema)
			want = append(want, "tenant_isolation PERMISSIVE ALL {public} USING "+rule+" CHECK "+rule)
			if extra, ok := finderPolicies[name]; ok {
				want = append(want, extra)
			}
		}
		for _, problem := range compare("policy", policies, want) {
			report(problem)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read tables: %v", err)
	}
	return problems
}

const readTableRights = `
	WITH rights AS (
		SELECT oid, relowner, relacl AS acl, NULL::name AS attname FROM pg_class
		WHERE relkind IN ('r', 'p', 'v', 'm', 'f', 'S') AND ` + ourSchemas + `
		UNION ALL
		SELECT pg_class.oid, relowner, attacl, attname FROM pg_class JOIN pg_attribute ON attrelid = pg_class.oid
		WHERE attacl IS NOT NULL AND ` + ourSchemas + `
	)
	SELECT concat(CASE grantee WHEN 0 THEN 'PUBLIC' ELSE grantee::regrole::text END, ' ', privilege_type,
		'(' || string_agg(attname, ',' ORDER BY attname) || ')', ' ', oid::regclass,
		CASE WHEN bool_or(is_grantable) THEN ' and may pass it on' END)
	FROM rights, aclexplode(acl) WHERE grantee <> relowner
	GROUP BY grantee, privilege_type, oid, attname IS NULL`

const readDefinerFunctions = `
	SELECT format('%s as %s for %s', pg_proc.oid::regprocedure, proowner::regrole,
		(SELECT string_agg(CASE grantee WHEN 0 THEN 'PUBLIC' ELSE grantee::regrole::text END, ',' ORDER BY grantee)
			FROM aclexplode(coalesce(proacl, acldefault('f', proowner))) WHERE grantee <> proowner))
	FROM pg_proc WHERE prosecdef AND pronamespace NOT IN ('pg_catalog'::regnamespace, 'information_schema'::regnamespace)`

func allProblems(t *testing.T, tx pgx.Tx) []string {
	t.Helper()
	return slices.Concat(
		tableProblems(t, tx),
		compare("right", list(t, tx, readTableRights), tableRights),
		compare("function", list(t, tx, readDefinerFunctions), definerFunctions),
	)
}

func asCoreOwner(t *testing.T, work func(pgx.Tx)) {
	t.Helper()
	tx, err := openDatabase(t, "core_owner").Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	work(tx)
}

func TestTablesPoliciesAndRightsAreOnTheLists(t *testing.T) {
	asCoreOwner(t, func(tx pgx.Tx) {
		for _, problem := range allProblems(t, tx) {
			t.Error(problem)
		}
	})
}

// Makes each mistake in a transaction that is undone, to prove that the test above would fail.
func TestMistakesAreNoticed(t *testing.T) {
	var partition string
	asCoreOwner(t, func(tx pgx.Tx) {
		partition = list(t, tx, "SELECT min(inhrelid::regclass::text) FROM pg_inherits WHERE inhparent = 'events.event_log'::regclass")[0]
	})
	for _, mistake := range []struct{ statement, problem string }{
		{"CREATE TABLE core.planted (tenant_id uuid)", "core.planted: row-level security"},
		{"CREATE TABLE core.planted (tenant_id uuid)", "core.planted: policy missing"},
		{"CREATE VIEW core.planted AS SELECT 1 AS one", "core.planted: only tables"},
		{"CREATE MATERIALIZED VIEW core.planted AS SELECT 1 AS one", "core.planted: only tables"},
		{"ALTER TABLE core.tenants DISABLE ROW LEVEL SECURITY", "core.tenants: row-level security"},
		{"ALTER TABLE events.outbox NO FORCE ROW LEVEL SECURITY", "events.outbox: row-level security"},
		{"ALTER TABLE " + partition + " NO FORCE ROW LEVEL SECURITY", partition + ": row-level security"},
		{"CREATE POLICY planted ON " + partition + " USING (true)", partition + ": policy not on the list"},
		{"CREATE POLICY planted ON core.tenants USING (true)", "core.tenants: policy not on the list"},
		{"ALTER POLICY tenant_isolation ON events.event_log USING (true)", "events.event_log: policy not on the list"},
		{"ALTER POLICY tenant_isolation ON events.event_log WITH CHECK (true)", "events.event_log: policy not on the list"},
		{"ALTER POLICY find_unpublished ON events.outbox TO PUBLIC", "events.outbox: policy not on the list"},
		{"DROP POLICY tenant_isolation ON core.tenants", "core.tenants: policy missing"},
		{"GRANT SELECT ON events.outbox TO swiftlab_core_dispatch", "right not on the list: swiftlab_core_dispatch SELECT events.outbox"},
		{"GRANT SELECT (id) ON events.outbox TO swiftlab_core_dispatch", "right not on the list: swiftlab_core_dispatch SELECT(id) events.outbox"},
		{"GRANT SELECT (payload) ON events.outbox TO swiftlab_core_finder", "right not on the list: swiftlab_core_finder SELECT("},
		{"GRANT SELECT ON " + partition + " TO swiftlab_core", "right not on the list: swiftlab_core SELECT " + partition},
		{"GRANT DELETE ON events.event_log TO PUBLIC", "right not on the list: PUBLIC DELETE events.event_log"},
		{"GRANT EXECUTE ON FUNCTION events.prepare_event_partitions() TO PUBLIC", "function not on the list: events.prepare_event_partitions()"},
		{"CREATE FUNCTION core.planted() RETURNS integer LANGUAGE sql SECURITY DEFINER RETURN 1", "function not on the list: core.planted()"},
	} {
		asCoreOwner(t, func(tx pgx.Tx) {
			if _, err := tx.Exec(t.Context(), mistake.statement); err != nil {
				t.Fatalf("%s: %v", mistake.statement, err)
			}
			problems := allProblems(t, tx)
			if !slices.ContainsFunc(problems, func(problem string) bool { return strings.HasPrefix(problem, mistake.problem) }) {
				t.Errorf("%s: found only %q", mistake.statement, problems)
			}
		})
	}
}

// Tries every table as every user that can sign in, wherever the lists give no right.
func TestUsersAreRefusedWhereTheyHaveNoRight(t *testing.T) {
	var tables []string
	asCoreOwner(t, func(tx pgx.Tx) {
		tables = list(t, tx, `SELECT oid::regclass::text FROM pg_class WHERE relkind IN ('r', 'p') AND `+ourSchemas)
	})
	tried := 0
	for user := range databaseUsers {
		conn := openDatabase(t, user)
		for _, table := range tables {
			if user == serviceOf(table)+"_owner" {
				continue
			}
			column := query[string](t, conn, `SELECT quote_ident(attname) FROM pg_attribute
				WHERE attnum > 0 AND NOT attisdropped AND attrelid = (SELECT oid FROM pg_class WHERE oid::regclass::text = $1)
				ORDER BY attnum DESC LIMIT 1`, table)
			for verb, statement := range map[string]string{
				"SELECT":   "SELECT FROM " + table,
				"INSERT":   "INSERT INTO " + table + " DEFAULT VALUES",
				"UPDATE":   "UPDATE " + table + " SET " + column + " = DEFAULT",
				"DELETE":   "DELETE FROM " + table,
				"TRUNCATE": "TRUNCATE " + table,
			} {
				mayDoSo := slices.ContainsFunc(tableRights, func(right string) bool {
					return strings.HasPrefix(right, "swiftlab_"+user+" "+verb) && strings.HasSuffix(right, " "+table)
				})
				if mayDoSo {
					continue
				}
				tried++
				if _, err := try(t, conn, "", statement, false); !isRefused(err) {
					t.Errorf("%s was not refused: %s: %v", user, statement, err)
				}
			}
		}
	}
	if tried == 0 {
		t.Error("nothing was tried")
	}
}
