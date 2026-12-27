//go:build integration

package services_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/postgrestest"
	authservices "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	eventservices "github.com/swift-lab/swift-lab/services/core/internal/modules/events/services"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/tenants/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

type inbox struct {
	emails []ports.Email
	fail   error
}

func (i *inbox) Send(_ context.Context, email ports.Email) error {
	i.emails = append(i.emails, email)
	return i.fail
}

func setUp(t *testing.T) (context.Context, *postgres.Database, *inbox, *services.Workspaces) {
	t.Helper()
	database, mail, clock := postgrestest.Open(t), new(inbox), platform.SystemClock{}
	events := eventservices.NewRecorder(clock)
	invitations := authservices.NewInvitations(clock, events, "https://swiftlab.example/")
	ctx := platform.WithCorrelationID(t.Context(), uuid.New().String())
	return ctx, database, mail, services.NewWorkspaces(database, events, invitations, mail)
}

func newWorkspace() services.NewWorkspace {
	return services.NewWorkspace{
		Name: "SYNTHETIC Foods", Address: "synthetic-" + strings.ToLower(rand.Text()), Industry: "Food", Country: "NG",
		TimeZone: "Africa/Lagos", DataRegion: "local", MonthlyTokens: 1000, AdminName: "Synthetic Admin", AdminEmail: "Admin@Example.TEST",
	}
}

func rows(t *testing.T, database *postgres.Database, tenant uuid.UUID, sql string) []string {
	t.Helper()
	var found []string
	err := database.InTenant(t.Context(), tenant, func(tx pgx.Tx) error {
		result, err := tx.Query(t.Context(), sql)
		if err != nil {
			return err
		}
		found, err = pgx.CollectRows(result, pgx.RowTo[string])
		return err
	})
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return found
}

// The hash of the token in an invitation, as it must be stored.
func hashInLink(t *testing.T, email ports.Email, tenant uuid.UUID) []byte {
	t.Helper()
	match := regexp.MustCompile(`https://swiftlab\.example/invitation#([0-9a-f-]{36})\.(\S+)`).FindStringSubmatch(email.Text)
	if match == nil || match[1] != tenant.String() {
		t.Fatalf("no link for this workspace in %q", email.Text)
	}
	secret, err := base64.RawURLEncoding.DecodeString(match[2])
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(secret)
	return sum[:]
}

func openHashes(t *testing.T, database *postgres.Database, tenant uuid.UUID) []string {
	t.Helper()
	return rows(t, database, tenant, "SELECT encode(token_hash, 'base64') FROM core.one_time_tokens WHERE used_at IS NULL AND expires_at > now()")
}

func TestCreateInvitesTheFirstAdminAndRecordsTheOperator(t *testing.T) {
	ctx, database, mail, workspaces := setUp(t)
	operator := uuid.New()
	tenant, err := workspaces.Create(ctx, operator, newWorkspace())
	if err != nil {
		t.Fatal(err)
	}

	if got := rows(t, database, tenant, "SELECT plan || ' ' || status FROM core.tenants"); !slices.Equal(got, []string{"pilot active"}) {
		t.Errorf("workspace = %v", got)
	}
	admin := rows(t, database, tenant, `SELECT concat_ws(' ', email, kind, status, role, password_hash)
		FROM core.users JOIN core.role_assignments ON user_id = users.id`)
	if !slices.Equal(admin, []string{"admin@example.test staff invited tenant_admin"}) {
		t.Errorf("admin = %v", admin)
	}

	if len(mail.emails) != 1 || mail.emails[0].To != "admin@example.test" {
		t.Fatalf("emails = %v", mail.emails)
	}
	hash := base64.StdEncoding.EncodeToString(hashInLink(t, mail.emails[0], tenant))
	if got := openHashes(t, database, tenant); !slices.Equal(got, []string{hash}) {
		t.Errorf("stored hashes = %v, want %s", got, hash)
	}
	life := rows(t, database, tenant, "SELECT round(extract(epoch FROM expires_at - now()) / 86400)::text FROM core.one_time_tokens")
	if !slices.Equal(life, []string{"7"}) {
		t.Errorf("the invitation lasts %v days", life)
	}

	events := rows(t, database, tenant, "SELECT concat_ws(' ', subject_type, action, actor_type, actor_id) FROM events.event_log ORDER BY id")
	by := " operator " + operator.String()
	if want := []string{"tenant created" + by, "user invited" + by, "user roles_changed" + by}; !slices.Equal(events, want) {
		t.Errorf("events = %v, want %v", events, want)
	}
	for _, text := range rows(t, database, tenant, "SELECT to_jsonb(e)::text FROM events.event_log e UNION ALL SELECT payload::text FROM events.outbox") {
		if lower := strings.ToLower(text); strings.Contains(lower, "synthetic") || strings.Contains(lower, "example.test") {
			t.Errorf("an event holds personal data: %s", text)
		}
	}
}

func TestInvitingAgainEndsTheEarlierLink(t *testing.T) {
	ctx, database, mail, workspaces := setUp(t)
	operator := uuid.New()
	tenant, err := workspaces.Create(ctx, operator, newWorkspace())
	if err != nil {
		t.Fatal(err)
	}
	if err := workspaces.InviteAdminAgain(ctx, operator, tenant, "ADMIN@example.test"); err != nil {
		t.Fatal(err)
	}
	if len(mail.emails) != 2 {
		t.Fatalf("%d emails were sent", len(mail.emails))
	}
	first, second := hashInLink(t, mail.emails[0], tenant), hashInLink(t, mail.emails[1], tenant)
	if bytes.Equal(first, second) {
		t.Error("the same link was sent again")
	}
	if got := openHashes(t, database, tenant); !slices.Equal(got, []string{base64.StdEncoding.EncodeToString(second)}) {
		t.Errorf("open invitations = %v", got)
	}

	if err := workspaces.InviteAdminAgain(ctx, operator, tenant, "other@example.test"); !errors.Is(err, authservices.ErrNoOpenInvitation) {
		t.Errorf("unknown admin: %v", err)
	}
	if err := workspaces.InviteAdminAgain(ctx, operator, uuid.New(), "admin@example.test"); !errors.Is(err, services.ErrNoWorkspace) {
		t.Errorf("unknown workspace: %v", err)
	}
	for name, change := range map[string]string{
		"an active admin":      "UPDATE core.users SET status = 'active'",
		"someone not an admin": "UPDATE core.users SET status = 'invited'; DELETE FROM core.role_assignments",
	} {
		err := database.InTenant(ctx, tenant, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, change); return err })
		if err != nil {
			t.Fatal(err)
		}
		if err := workspaces.InviteAdminAgain(ctx, operator, tenant, "admin@example.test"); !errors.Is(err, authservices.ErrNoOpenInvitation) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(mail.emails) != 2 {
		t.Error("a refused invitation was sent")
	}
}

func TestAWrongWorkspaceIsRefusedAndNotSaved(t *testing.T) {
	ctx, _, mail, workspaces := setUp(t)
	taken := newWorkspace()
	if _, err := workspaces.Create(ctx, uuid.New(), taken); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*services.NewWorkspace){
		"no name":           func(w *services.NewWorkspace) { w.Name = " " },
		"two lines":         func(w *services.NewWorkspace) { w.Name = "a\nb" },
		"taken address":     func(w *services.NewWorkspace) { w.Address = taken.Address },
		"reserved address":  func(w *services.NewWorkspace) { w.Address = "admin" },
		"short address":     func(w *services.NewWorkspace) { w.Address = "ab" },
		"capital letters":   func(w *services.NewWorkspace) { w.Address = "Synthetic" },
		"wrong country":     func(w *services.NewWorkspace) { w.Country = "N1" },
		"no data region":    func(w *services.NewWorkspace) { w.DataRegion = "" },
		"server time zone":  func(w *services.NewWorkspace) { w.TimeZone = "Local" },
		"unknown time zone": func(w *services.NewWorkspace) { w.TimeZone = "Africa/Nowhere" },
		"no token budget":   func(w *services.NewWorkspace) { w.MonthlyTokens = 0 },
	} {
		workspace := newWorkspace()
		change(&workspace)
		if id, err := workspaces.Create(ctx, uuid.New(), workspace); !errors.Is(err, services.ErrInvalidWorkspace) || id != uuid.Nil() {
			t.Errorf("%s: %v", name, err)
		}
	}

	// The address stays free when the admin is refused, so the workspace was not saved either.
	workspace := newWorkspace()
	workspace.AdminEmail = "not an address"
	if _, err := workspaces.Create(ctx, uuid.New(), workspace); err == nil {
		t.Error("a wrong email address was accepted")
	}
	workspace.AdminEmail = "admin@example.test"
	if _, err := workspaces.Create(ctx, uuid.New(), workspace); err != nil {
		t.Errorf("the failed attempt left something behind: %v", err)
	}
	if len(mail.emails) != 2 {
		t.Errorf("%d emails were sent, want 2", len(mail.emails))
	}
}

func TestAFailedEmailKeepsTheWorkspace(t *testing.T) {
	ctx, database, mail, workspaces := setUp(t)
	mail.fail = errors.New("synthetic failure")
	tenant, err := workspaces.Create(ctx, uuid.New(), newWorkspace())
	if !errors.Is(err, services.ErrEmailNotSent) || tenant == uuid.Nil() {
		t.Fatalf("workspace %s, error %v", tenant, err)
	}
	if _, secret, _ := strings.Cut(mail.emails[0].Text, "#"); strings.Contains(err.Error(), secret[:36]) {
		t.Error("the error shows the link")
	}
	if len(openHashes(t, database, tenant)) != 1 {
		t.Error("the workspace was not saved")
	}
	mail.fail = nil
	if err := workspaces.InviteAdminAgain(ctx, uuid.New(), tenant, "admin@example.test"); err != nil {
		t.Errorf("invite again: %v", err)
	}
}
