//go:build integration

package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/postgrestest"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/events/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/events/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

// PostgreSQL error codes.
const (
	noRight       = "42501"
	eventIsFixed  = "23001"
	breaksAnyRule = "23514"
)

func wantCode(t *testing.T, what string, err error, want string) {
	t.Helper()
	var problem *pgconn.PgError
	if !errors.As(err, &problem) || problem.Code != want {
		t.Errorf("%s: error = %v, want code %s", what, err, want)
	}
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func created(subject uuid.UUID) schema.DomainEventData {
	return schema.DomainEventData{
		Action: "created", ActorType: schema.System, SubjectType: schema.Tenant, SubjectID: subject.String(),
	}
}

// Renames the tenant, records the event, and then runs the rest in the same transaction.
func change(t *testing.T, database *postgres.Database, tenant uuid.UUID, data schema.DomainEventData, rest func(pgx.Tx) error) error {
	t.Helper()
	ctx := platform.WithCorrelationID(t.Context(), uuid.New().String())
	return database.InTenant(ctx, tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE core.tenants SET name = 'changed'"); err != nil {
			return err
		}
		if err := services.NewRecorder(fixedClock{time.Now()}).Record(ctx, tx, tenant, data); err != nil {
			return err
		}
		return rest(tx)
	})
}

func nothing(pgx.Tx) error { return nil }

func recordFor(t *testing.T, database *postgres.Database, tenants ...uuid.UUID) {
	t.Helper()
	for _, tenant := range tenants {
		if err := change(t, database, tenant, created(tenant), nothing); err != nil {
			t.Fatalf("record: %v", err)
		}
	}
}

func value[T any](t *testing.T, tx pgx.Tx, sql string, arguments ...any) T {
	t.Helper()
	var result T
	if err := tx.QueryRow(t.Context(), sql, arguments...).Scan(&result); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return result
}

// Runs work as the owner of the tables, and then undoes it.
func asOwner(t *testing.T, tenant string, work func(pgx.Tx) error) error {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), os.Getenv("OWNER_DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect as owner: %v", err)
	}
	defer conn.Close(context.Background())
	tx, err := conn.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	value[string](t, tx, "SELECT set_config('app.tenant_id', $1, true)", tenant)
	return work(tx)
}

func snakeCase(name string) string {
	var result strings.Builder
	for _, letter := range name {
		if unicode.IsUpper(letter) {
			result.WriteByte('_')
		}
		result.WriteRune(unicode.ToLower(letter))
	}
	return result.String()
}

func TestAChangeItsEventAndItsMessageAreSavedTogether(t *testing.T) {
	database := postgrestest.Open(t)
	tenant, _ := postgrestest.TwoTenants(t, database)
	id := func() *string { value := uuid.NewV7().String(); return &value }
	text := func(value string) *string { return &value }
	started, ended, visit := time.Now().Add(-time.Hour).UTC().Truncate(time.Millisecond), time.Now().UTC().Truncate(time.Millisecond), int64(2)
	// Every field differs, so a value saved in the wrong column shows.
	data := schema.DomainEventData{
		Action: "transitioned", ActorID: id(), ActorType: schema.ActorTypePerson, BlueprintVersionID: id(),
		BranchID: id(), DepartmentID: id(), EndedAt: &ended, FromState: text("from"), IsTest: true,
		OrganisationID: id(), Outcome: text("done"), ProcessID: id(), RecordID: id(), RoleKey: text("role"),
		RunID: id(), StartedAt: &started, StepKey: text("step"), StepVisit: &visit, SubjectID: *id(),
		SubjectType: schema.Run, ToState: text("to"),
	}
	if err := change(t, database, tenant, data, nothing); err != nil {
		t.Fatal(err)
	}

	err := database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
		if got := value[string](t, tx, "SELECT name FROM core.tenants"); got != "changed" {
			t.Errorf("name = %q", got)
		}
		row := value[map[string]any](t, tx, "SELECT to_jsonb(e) FROM events.event_log e")
		message := value[map[string]any](t, tx, "SELECT to_jsonb(o) FROM events.outbox o")
		payload := message["payload"].(map[string]any)
		sent := payload["data"].(map[string]any)
		if len(sent) != 23 {
			t.Errorf("the message has %d fields, so this test does not cover them all", len(sent))
		}
		sent["id"], sent["correlationId"], sent["recordedAt"] = sent["eventId"], payload["correlationId"], payload["occurredAt"]
		delete(sent, "eventId")
		for field, want := range sent {
			got := row[snakeCase(field)]
			if strings.HasSuffix(field, "At") {
				first, _ := time.Parse(time.RFC3339, got.(string))
				second, err := time.Parse(time.RFC3339, want.(string))
				if err != nil || !first.Equal(second) {
					t.Errorf("%s = %v in the log and %v in the message", field, got, want)
				}
				continue
			}
			one, _ := json.Marshal(got)
			other, _ := json.Marshal(want)
			if string(one) != string(other) {
				t.Errorf("%s = %s in the log and %s in the message", field, one, other)
			}
		}
		if message["id"] != row["id"] || message["subject"] != "events.domain.run" || message["ordering_key"] != *data.RecordID {
			t.Errorf("message = %v", message)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAFailureLeavesNoChangeNoEventAndNoMessage(t *testing.T) {
	database := postgrestest.Open(t)
	tenant, other := postgrestest.TwoTenants(t, database)
	failure := errors.New("synthetic failure")

	if err := change(t, database, tenant, created(tenant), func(pgx.Tx) error { return failure }); !errors.Is(err, failure) {
		t.Errorf("error = %v", err)
	}
	note := "synthetic"
	withMetadata := created(tenant)
	withMetadata.Metadata = map[string]*schema.Metadatum{"note": {String: &note}}
	if err := change(t, database, tenant, withMetadata, nothing); !errors.Is(err, domain.ErrMetadataNotAllowed) {
		t.Errorf("unlisted metadata: error = %v", err)
	}
	withoutAction := created(tenant)
	withoutAction.Action = ""
	wantCode(t, "no action", change(t, database, tenant, withoutAction, nothing), breaksAnyRule)

	ctx := platform.WithCorrelationID(t.Context(), uuid.New().String())
	recorder := services.NewRecorder(fixedClock{time.Now()})
	wantCode(t, "event of another tenant", database.InTenant(ctx, tenant, func(tx pgx.Tx) error {
		return recorder.Record(ctx, tx, other, created(other))
	}), noRight)
	err := database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
		return recorder.Record(t.Context(), tx, tenant, created(tenant))
	})
	if !errors.Is(err, services.ErrNoCorrelationID) {
		t.Errorf("no correlation ID: error = %v", err)
	}

	err = database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
		if got := value[string](t, tx, "SELECT name FROM core.tenants"); got == "changed" {
			t.Error("the change was saved")
		}
		if got := value[int](t, tx, "SELECT (SELECT count(*) FROM events.event_log) + (SELECT count(*) FROM events.outbox)"); got != 0 {
			t.Errorf("%d events and messages were saved", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestATenantSeesOnlyItsOwnEventsAndMessages(t *testing.T) {
	database := postgrestest.Open(t)
	first, second := postgrestest.TwoTenants(t, database)
	recordFor(t, database, first, second)
	for _, table := range []string{"events.event_log", "events.outbox"} {
		count := "SELECT count(*) FROM " + table
		err := database.InTenant(t.Context(), first, func(tx pgx.Tx) error {
			if all, others := value[int](t, tx, count), value[int](t, tx, count+" WHERE tenant_id <> $1", first.String()); all != 1 || others != 0 {
				t.Errorf("%s: %d rows visible, %d of other tenants", table, all, others)
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
		err = asOwner(t, "", func(tx pgx.Tx) error {
			if got := value[int](t, tx, count); got != 0 {
				t.Errorf("%s: the owner sees %d rows without a tenant", table, got)
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	}
}

func partitions(t *testing.T, tx pgx.Tx) []string {
	t.Helper()
	return value[[]string](t, tx, `SELECT array_agg(inhrelid::regclass::text ORDER BY 1)
		FROM pg_inherits WHERE inhparent = 'events.event_log'::regclass`)
}

func TestEventsCannotBeChangedOrDeleted(t *testing.T) {
	database := postgrestest.Open(t)
	tenant, _ := postgrestest.TwoTenants(t, database)
	recordFor(t, database, tenant)

	tables := []string{"events.event_log"}
	if err := asOwner(t, "", func(tx pgx.Tx) error { tables = append(tables, partitions(t, tx)...); return nil }); err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		for _, statement := range []string{"UPDATE " + table + " SET action = 'x'", "DELETE FROM " + table, "TRUNCATE " + table} {
			run := func(tx pgx.Tx) error { _, err := tx.Exec(t.Context(), statement); return err }
			wantCode(t, "service: "+statement, database.InTenant(t.Context(), tenant, run), noRight)
			wantCode(t, "owner: "+statement, asOwner(t, tenant.String(), run), eventIsFixed)
			wantCode(t, "owner without a tenant: "+statement, asOwner(t, "", run), eventIsFixed)
		}
	}
}

func TestPartitionsCannotBeReachedDirectly(t *testing.T) {
	database := postgrestest.Open(t)
	tenant, _ := postgrestest.TwoTenants(t, database)
	recordFor(t, database, tenant)
	err := asOwner(t, tenant.String(), func(tx pgx.Tx) error {
		for _, partition := range partitions(t, tx) {
			if got := value[int](t, tx, "SELECT count(*) FROM "+partition); got != 0 {
				t.Errorf("the owner reads %d events in %s", got, partition)
			}
			err := database.InTenant(t.Context(), tenant, func(service pgx.Tx) error {
				_, err := service.Exec(t.Context(), "SELECT FROM "+partition)
				return err
			})
			wantCode(t, "read "+partition, err, noRight)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPartitionsAreReadyForThreeMonths(t *testing.T) {
	database := postgrestest.Open(t)
	results := make(chan error, 4)
	for range cap(results) {
		go func() { results <- database.PrepareEventPartitions(t.Context()) }()
	}
	for range cap(results) {
		if err := <-results; err != nil {
			t.Errorf("prepare: %v", err)
		}
	}

	now := time.Now().UTC()
	month := func(ahead int) time.Time {
		return time.Date(now.Year(), now.Month()+time.Month(ahead), 1, 0, 0, 0, 0, time.UTC)
	}
	var want []string
	for ahead := range 4 {
		want = append(want, "events.event_log_"+month(ahead).Format("2006_01"))
	}
	err := asOwner(t, "", func(tx pgx.Tx) error {
		if got := partitions(t, tx); !slices.Equal(got, want) {
			t.Errorf("partitions = %v, want %v", got, want)
		}
		// A missing month comes back, with UTC limits even when the session uses another time zone.
		last := want[3]
		if _, err := tx.Exec(t.Context(), "SET LOCAL TIME ZONE 'Africa/Lagos'; DROP TABLE "+last+"; SELECT events.prepare_event_partitions(); SET LOCAL TIME ZONE 'UTC'"); err != nil {
			return err
		}
		limits := value[string](t, tx, "SELECT pg_get_expr(relpartbound, oid) FROM pg_class WHERE oid = $1::text::regclass", last)
		const layout = "2006-01-02 15:04:05+00"
		if want := "FOR VALUES FROM ('" + month(3).Format(layout) + "') TO ('" + month(4).Format(layout) + "')"; limits != want {
			t.Errorf("limits = %s, want %s", limits, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOnlyTheFinderFunctionSeesWaitingMessagesOfEveryTenant(t *testing.T) {
	database := postgrestest.Open(t)
	first, second := postgrestest.TwoTenants(t, database)
	recordFor(t, database, first, second)
	const find = "SELECT coalesce(array_agg(tenant_id::text), '{}') FROM events.find_unpublished(100000)"
	const asDispatch = "SET LOCAL ROLE swiftlab_core_dispatch"
	found := func() (tenants []string) {
		t.Helper()
		// The tenant of this transaction makes no difference.
		err := database.InTenant(t.Context(), uuid.New(), func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), asDispatch); err != nil {
				return err
			}
			tenants = value[[]string](t, tx, find)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return tenants
	}

	if got := found(); !slices.Contains(got, first.String()) || !slices.Contains(got, second.String()) {
		t.Error("the messages of both tenants were not found")
	}
	for tenant, update := range map[uuid.UUID]string{
		first:  "UPDATE events.outbox SET published_at = now()",
		second: "UPDATE events.outbox SET next_attempt_at = now() + interval '1 hour'",
	} {
		err := database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(t.Context(), update)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := found(); slices.Contains(got, first.String()) || slices.Contains(got, second.String()) {
		t.Error("a message that is not waiting was found")
	}

	for name, statements := range map[string][]string{
		"the service without switching": {find},
		"the service as the finder":     {"SET LOCAL ROLE swiftlab_core_finder"},
		"changing a saved message":      {"UPDATE events.outbox SET payload = '{}'"},
		"deleting a message":            {"DELETE FROM events.outbox"},
	} {
		err := database.InTenant(t.Context(), first, func(tx pgx.Tx) error { return runAll(t, tx, statements) })
		wantCode(t, name, err, noRight)
	}
	const asFinder = "SET LOCAL ROLE swiftlab_core_finder"
	for name, statement := range map[string]string{
		"the finder reading a message": "SELECT payload FROM events.outbox",
		"the finder reading events":    "SELECT id FROM events.event_log",
		"the finder changing messages": "UPDATE events.outbox SET published_at = now()",
		"the finder creating a table":  "CREATE TABLE events.synthetic (id uuid)",
	} {
		err := asOwner(t, first.String(), func(tx pgx.Tx) error { return runAll(t, tx, []string{asFinder, statement}) })
		wantCode(t, name, err, noRight)
	}
}

// Trying a query is not enough: it can be refused for another reason while a right exists.
func TestDispatchHasNoRightOnAnyTable(t *testing.T) {
	err := asOwner(t, "", func(tx pgx.Tx) error {
		const reachable = `SELECT coalesce(array_agg(oid::regclass::text), '{}') FROM pg_class
			WHERE relkind IN ('r', 'p', 'v', 'm', 'f') AND relnamespace::regnamespace::text IN ('core', 'events')
				AND (has_any_column_privilege($1, oid, 'SELECT, INSERT, UPDATE, REFERENCES')
					OR has_table_privilege($1, oid, 'DELETE, TRUNCATE, TRIGGER'))`
		if got := value[[]string](t, tx, reachable, "swiftlab_core_dispatch"); len(got) > 0 {
			t.Errorf("dispatch has rights on %v", got)
		}
		// Proves that the query notices a right on a few columns.
		if got := value[[]string](t, tx, reachable, "swiftlab_core_finder"); !slices.Equal(got, []string{"events.outbox"}) {
			t.Errorf("the finder has rights on %v", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func runAll(t *testing.T, tx pgx.Tx, statements []string) error {
	t.Helper()
	for _, statement := range statements {
		if _, err := tx.Exec(t.Context(), statement); err != nil {
			return err
		}
	}
	return nil
}

func TestAMessageMustNameItsOwnTenantAndID(t *testing.T) {
	database := postgrestest.Open(t)
	tenant, other := postgrestest.TwoTenants(t, database)
	id, wrong := uuid.NewV7().String(), uuid.NewV7().String()
	for name, payload := range map[string]map[string]string{
		"another tenant":  {"id": id, "tenantId": other.String(), "type": "synthetic"},
		"another ID":      {"id": wrong, "tenantId": tenant.String(), "type": "synthetic"},
		"another subject": {"id": id, "tenantId": tenant.String(), "type": "other"},
		"no envelope":     {},
	} {
		err := database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(t.Context(), `INSERT INTO events.outbox (tenant_id, id, subject, ordering_key, payload)
				VALUES ($1::text::uuid, $2::text::uuid, 'synthetic', gen_random_uuid(), $3)`, tenant.String(), id, payload)
			return err
		})
		wantCode(t, name, err, breaksAnyRule)
	}
}
