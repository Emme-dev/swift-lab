//go:build integration

package services_test

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/postgrestest"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	eventservices "github.com/swift-lab/swift-lab/services/core/internal/modules/events/services"
	tenantservices "github.com/swift-lab/swift-lab/services/core/internal/modules/tenants/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const (
	password    = "synthetic password 1"
	newPassword = "synthetic password 2"
	agent       = "Synthetic Browser"
)

type clock struct {
	mutex sync.Mutex
	now   time.Time
}

func (c *clock) Now() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.now
}

func (c *clock) add(duration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.now = c.now.Add(duration)
}

type inbox struct {
	mutex  sync.Mutex
	emails []ports.Email
}

func (i *inbox) Send(_ context.Context, email ports.Email) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	i.emails = append(i.emails, email)
	return nil
}

// world is one new workspace whose admin has an open invitation.
type world struct {
	*testing.T
	ctx         context.Context
	database    *postgres.Database
	clock       *clock
	mail        *inbox
	accounts    *services.Accounts
	workspaces  *tenantservices.Workspaces
	tenant      uuid.UUID
	address     string
	adminInvite string
	providers   map[string]ports.IdentityProvider
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{
		T: t, ctx: platform.WithCorrelationID(t.Context(), uuid.New().String()),
		database: postgrestest.Open(t), clock: &clock{now: time.Now()}, mail: new(inbox),
		address: "synthetic-" + strings.ToLower(rand.Text()),
	}
	w.providers = map[string]ports.IdentityProvider{}
	box, err := domain.NewSecretBox(hex.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	events := eventservices.NewRecorder(w.clock)
	w.accounts = services.NewAccounts(w.database, w.clock, events, w.mail, box, w.providers, "https://swiftlab.example", slog.New(slog.DiscardHandler))
	t.Cleanup(w.accounts.Close)
	w.workspaces = tenantservices.NewWorkspaces(w.database, events, services.NewInvitations(w.clock, events, "https://swiftlab.example"), w.mail)
	w.tenant, err = w.workspaces.Create(w.ctx, uuid.New(), tenantservices.NewWorkspace{
		Name: "SYNTHETIC Foods", Address: w.address, Industry: "Food", Country: "NG", TimeZone: "Africa/Lagos",
		DataRegion: "local", MonthlyTokens: 1000, AdminName: "Synthetic Admin", AdminEmail: "admin@example.test",
	})
	if err != nil {
		t.Fatal(err)
	}
	w.adminInvite = w.link("invitation")
	return w
}

// link returns the token in the newest email.
func (w *world) link(page string) string {
	w.Helper()
	w.accounts.Close() // Waits for email that is still being sent.
	last := w.mail.emails[len(w.mail.emails)-1]
	match := regexp.MustCompile(`https://swiftlab\.example/` + page + `#(\S+)`).FindStringSubmatch(last.Text)
	if match == nil {
		w.Fatalf("no %s link in %q", page, last.Text)
	}
	return match[1]
}

func (w *world) must(err error) {
	w.Helper()
	if err != nil {
		w.Fatal(err)
	}
}

func (w *world) refused(what string, err, want error) {
	w.Helper()
	if !errors.Is(err, want) {
		w.Errorf("%s: error = %v, want %v", what, err, want)
	}
}

func (w *world) run(sql string, arguments ...any) {
	w.Helper()
	w.must(w.database.InTenant(w.ctx, w.tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(w.ctx, sql, arguments...)
		return err
	}))
}

func (w *world) rows(sql string, arguments ...any) (found []string) {
	w.Helper()
	w.must(w.database.InTenant(w.ctx, w.tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(w.ctx, sql, arguments...)
		if err != nil {
			return err
		}
		found, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	}))
	return found
}

func (w *world) actions() []string {
	w.Helper()
	return w.rows("SELECT action FROM events.event_log ORDER BY recorded_at, id")
}

// staff adds an active person without going through an invitation.
func (w *world) staff(email, role string) uuid.UUID {
	w.Helper()
	id := uuid.NewV7()
	w.run(`INSERT INTO core.users (tenant_id, id, kind, email, name, status, password_hash)
		VALUES ($1, $2, 'staff', $3, 'Synthetic Person', 'active', $4)`, w.tenant.String(), id.String(), email, domain.HashPassword(password))
	w.run(`INSERT INTO core.role_assignments (tenant_id, id, user_id, role) VALUES ($1, gen_random_uuid(), $2, $3)`,
		w.tenant.String(), id.String(), role)
	return id
}

func (w *world) signIn(email string) services.Outcome {
	w.Helper()
	outcome, err := w.accounts.SignIn(w.ctx, w.address, email, password, agent)
	w.must(err)
	return outcome
}

func (w *world) caller(outcome services.Outcome) services.Principal {
	w.Helper()
	caller, err := w.accounts.Authenticate(w.ctx, outcome.Session.Access, true)
	w.must(err)
	return caller
}

// code is what an authenticator app shows, worked out here a second time from RFC 6238.
func (w *world) code(secret string) string {
	w.Helper()
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	w.must(err)
	mac := hmac.New(sha1.New, key)
	_ = binary.Write(mac, binary.BigEndian, w.clock.Now().Unix()/30)
	sum := mac.Sum(nil)
	at := sum[19] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[at:])&0x7fffffff)%1_000_000)
}

func (w *world) wrongCode(secret string) string {
	if w.code(secret) == "000000" {
		return "999999"
	}
	return "000000"
}

// admin accepts the invitation and sets up two-factor sign-in.
func (w *world) admin() (outcome services.Outcome, secret string, codes []string) {
	w.Helper()
	first, err := w.accounts.AcceptInvitation(w.ctx, w.adminInvite, "Synthetic Admin", password, agent)
	w.must(err)
	return w.setUp(first)
}

func (w *world) setUp(first services.Outcome) (outcome services.Outcome, secret string, codes []string) {
	w.Helper()
	setup, err := w.accounts.StartSetup(w.ctx, first.Challenge)
	w.must(err)
	outcome, codes, err = w.accounts.ConfirmSetup(w.ctx, first.Challenge, w.code(setup.Secret), agent)
	w.must(err)
	w.clock.add(30 * time.Second) // A code works once.
	return outcome, setup.Secret, codes
}

func TestAnAdminAcceptsAndMustSetUpTwoFactor(t *testing.T) {
	w := newWorld(t)
	company, email, err := w.accounts.Invitation(w.ctx, w.adminInvite)
	if err != nil || company != "SYNTHETIC Foods" || email != "admin@example.test" {
		t.Fatalf("invitation: %q %q %v", company, email, err)
	}
	_, err = w.accounts.AcceptInvitation(w.ctx, w.adminInvite, "Admin", "too short", agent)
	w.refused("short password", err, domain.ErrInvalidPassword)

	first, err := w.accounts.AcceptInvitation(w.ctx, w.adminInvite, " New Name ", password, agent)
	w.must(err)
	if first.Status != services.TwoFactorSetupRequired || first.Session != nil {
		t.Fatalf("an admin without two-factor sign-in got %+v", first)
	}
	_, err = w.accounts.AcceptInvitation(w.ctx, w.adminInvite, "Admin", password, agent)
	w.refused("second use of the link", err, services.ErrLinkNotValid)

	setup, err := w.accounts.StartSetup(w.ctx, first.Challenge)
	w.must(err)
	_, _, err = w.accounts.ConfirmSetup(w.ctx, first.Challenge, w.wrongCode(setup.Secret), agent)
	w.refused("wrong first code", err, services.ErrWrongCode)
	outcome, codes, err := w.accounts.ConfirmSetup(w.ctx, first.Challenge, w.code(setup.Secret), agent)
	w.must(err)
	_, err = w.accounts.StartSetup(w.ctx, first.Challenge)
	w.refused("used challenge", err, services.ErrSignInFailed)
	if len(codes) != 10 {
		t.Errorf("%d recovery codes", len(codes))
	}

	caller := w.caller(outcome)
	if caller.UserName != "New Name" || !caller.HasTwoFactor || !slices.Equal(caller.RoleNames(), []string{"tenant_admin"}) || caller.TimeZone != "Africa/Lagos" {
		t.Errorf("caller = %+v", caller)
	}
	_, err = w.accounts.StartOwnSetup(w.ctx, caller)
	w.refused("setting up twice", err, services.ErrTwoFactorIsOn)

	want := []string{"invitation_accepted", "two_factor_enabled", "signed_in"}
	if got := w.actions(); !slices.Equal(got[len(got)-3:], want) {
		t.Errorf("events = %v", got)
	}
	// Nothing that opens an account may be readable in the database, and no event holds personal data.
	everything := strings.ToLower(strings.Join(w.rows(`SELECT to_jsonb(t)::text FROM core.users t UNION ALL SELECT to_jsonb(t)::text FROM core.sessions t
		UNION ALL SELECT to_jsonb(t)::text FROM core.one_time_tokens t UNION ALL SELECT to_jsonb(t)::text FROM core.recovery_codes t`), " "))
	raw, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(setup.Secret)
	for what, secret := range map[string]string{
		"password": password, "two-factor secret": hex.EncodeToString(raw), "recovery code": codes[0],
		"access token": strings.Split(outcome.Session.Access, ".")[1], "link": strings.Split(w.adminInvite, ".")[1],
	} {
		if strings.Contains(everything, strings.ToLower(secret)) {
			t.Errorf("the %s is stored", what)
		}
	}
	for _, text := range w.rows("SELECT to_jsonb(e)::text FROM events.event_log e UNION ALL SELECT payload::text FROM events.outbox") {
		if strings.Contains(text, "example.test") || strings.Contains(text, "Name") || strings.Contains(text, agent) {
			t.Errorf("an event holds personal data: %s", text)
		}
	}
}

func TestCodesWorkOnce(t *testing.T) {
	w := newWorld(t)
	_, secret, codes := w.admin()

	challenged := w.signIn("ADMIN@example.test ")
	if challenged.Status != services.TwoFactorRequired || challenged.Session != nil {
		t.Fatalf("the password alone gave %+v", challenged)
	}
	code := w.code(secret)
	outcome, err := w.accounts.EnterCode(w.ctx, challenged.Challenge, code, agent)
	w.must(err)
	w.caller(outcome)
	_, err = w.accounts.EnterCode(w.ctx, challenged.Challenge, code, agent)
	w.refused("used challenge", err, services.ErrSignInFailed)
	_, err = w.accounts.EnterCode(w.ctx, w.signIn("admin@example.test").Challenge, code, agent)
	w.refused("code seen before", err, services.ErrSignInFailed)

	outcome, err = w.accounts.EnterRecoveryCode(w.ctx, w.signIn("admin@example.test").Challenge, strings.ToLower(codes[3]), agent)
	w.must(err)
	w.caller(outcome)
	_, err = w.accounts.EnterRecoveryCode(w.ctx, w.signIn("admin@example.test").Challenge, codes[3], agent)
	w.refused("used recovery code", err, services.ErrSignInFailed)
	if got := w.actions(); !slices.Contains(got, "recovery_code_used") {
		t.Errorf("events = %v", got)
	}

	late := w.signIn("admin@example.test")
	w.clock.add(domain.ChallengeLifetime)
	_, err = w.accounts.EnterCode(w.ctx, late.Challenge, w.code(secret), agent)
	w.refused("late code", err, services.ErrSignInFailed)

	stopped := w.signIn("admin@example.test")
	w.run("UPDATE core.users SET status = 'deactivated'")
	_, err = w.accounts.EnterCode(w.ctx, stopped.Challenge, w.code(secret), agent)
	w.refused("deactivated between password and code", err, services.ErrSignInFailed)
}

func TestEveryRefusedSignInIsTheSame(t *testing.T) {
	w := newWorld(t)
	w.staff("active@example.test", "staff")
	w.staff("gone@example.test", "staff")
	w.run("UPDATE core.users SET status = 'deactivated' WHERE email = 'gone@example.test'")
	w.staff("locked@example.test", "staff")
	w.run("UPDATE core.users SET locked_until = $1 WHERE email = 'locked@example.test'", w.clock.Now().Add(time.Minute))
	other := newWorld(t)
	other.staff("elsewhere@example.test", "staff")

	for name, one := range map[string][3]string{
		"unknown workspace":        {"synthetic-nowhere", "active@example.test", password},
		"unknown email":            {w.address, "nobody@example.test", password},
		"not an email":             {w.address, "nobody", password},
		"wrong password":           {w.address, "active@example.test", "wrong"},
		"invited":                  {w.address, "admin@example.test", password},
		"deactivated":              {w.address, "gone@example.test", password},
		"locked":                   {w.address, "locked@example.test", password},
		"account of another":       {w.address, "elsewhere@example.test", password},
		"own account in another's": {other.address, "active@example.test", password},
	} {
		outcome, err := w.accounts.SignIn(w.ctx, one[0], one[1], one[2], agent)
		if err != services.ErrSignInFailed || outcome != (services.Outcome{}) {
			t.Errorf("%s: %+v, %v", name, outcome, err)
		}
	}
	if got := w.signIn("active@example.test"); got.Status != services.SignedIn {
		t.Errorf("the right details gave %+v", got)
	}
	if _, err := w.accounts.SignIn(w.ctx, " "+strings.ToUpper(w.address), "Active@Example.test", password, agent); err != nil {
		t.Errorf("another way of typing: %v", err)
	}
	w.run("UPDATE core.tenants SET status = 'suspended'")
	_, err := w.accounts.SignIn(w.ctx, w.address, "active@example.test", password, agent)
	w.refused("suspended workspace", err, services.ErrSignInFailed)
}

func TestTenFailuresLockTheAccount(t *testing.T) {
	w := newWorld(t)
	w.staff("person@example.test", "staff")
	wrong := func(times int) {
		for range times {
			_, err := w.accounts.SignIn(w.ctx, w.address, "person@example.test", "wrong", agent)
			w.refused("wrong password", err, services.ErrSignInFailed)
		}
	}
	wrong(9)
	w.signIn("person@example.test") // Starts the count again.
	wrong(9)
	w.signIn("person@example.test")

	// All at once must not give more than ten tries.
	var group sync.WaitGroup
	for range 15 {
		group.Go(func() { _, _ = w.accounts.SignIn(w.ctx, w.address, "person@example.test", "wrong", agent) })
	}
	group.Wait()
	if got := w.rows("SELECT failed_sign_ins::text FROM core.users WHERE email = 'person@example.test'"); got[0] != "10" {
		t.Errorf("%s failures were counted", got[0])
	}
	_, err := w.accounts.SignIn(w.ctx, w.address, "person@example.test", password, agent)
	w.refused("right password while locked", err, services.ErrSignInFailed)
	w.accounts.Close()
	if len(w.mail.emails) != 2 || w.mail.emails[1].To != "person@example.test" || !strings.Contains(w.mail.emails[1].Subject, "locked") {
		t.Errorf("emails = %+v", w.mail.emails)
	}

	w.clock.add(15 * time.Minute)
	wrong(1) // The count starts again after the lock.
	w.signIn("person@example.test")
}

func TestWrongCodesCountTogetherWithWrongPasswords(t *testing.T) {
	w := newWorld(t)
	_, secret, _ := w.admin()
	for range 5 {
		_, err := w.accounts.SignIn(w.ctx, w.address, "admin@example.test", "wrong", agent)
		w.refused("wrong password", err, services.ErrSignInFailed)
	}
	challenged := w.signIn("admin@example.test") // Does not start the count again.
	locked := func(what string, err error) {
		t.Helper()
		var lock *services.LockedError
		if !errors.As(err, &lock) || lock.Remaining.Round(time.Second) != 15*time.Minute {
			t.Errorf("%s: error = %v", what, err)
		}
	}
	for i := range 5 {
		var err error
		if i%2 == 0 {
			_, err = w.accounts.EnterCode(w.ctx, challenged.Challenge, w.wrongCode(secret), agent)
		} else {
			_, err = w.accounts.EnterRecoveryCode(w.ctx, challenged.Challenge, "AAAA-AAAA-AAAA-AAAA", agent)
		}
		if i < 4 {
			w.refused("wrong code", err, services.ErrSignInFailed)
		} else {
			locked("tenth failure", err)
		}
	}
	_, err := w.accounts.EnterCode(w.ctx, challenged.Challenge, w.code(secret), agent)
	locked("right code while locked", err)
	_, err = w.accounts.SignIn(w.ctx, w.address, "admin@example.test", password, agent)
	w.refused("right password while locked", err, services.ErrSignInFailed) // This step never says so.

	w.run("UPDATE core.users SET status = 'deactivated'")
	_, err = w.accounts.EnterCode(w.ctx, challenged.Challenge, w.code(secret), agent)
	w.refused("deactivated while locked", err, services.ErrSignInFailed)
}

func TestCompanyNameBeforeSignIn(t *testing.T) {
	w := newWorld(t)
	for _, address := range []string{w.address, " " + strings.ToUpper(w.address)} {
		if name, err := w.accounts.CompanyName(w.ctx, address); err != nil || name != "SYNTHETIC Foods" {
			t.Errorf("%q: %q, %v", address, name, err)
		}
	}
	_, err := w.accounts.CompanyName(w.ctx, "synthetic-nowhere")
	w.refused("unknown workspace", err, services.ErrNoWorkspace)
	w.run("UPDATE core.tenants SET status = 'suspended'")
	_, err = w.accounts.CompanyName(w.ctx, w.address)
	w.refused("suspended workspace", err, services.ErrNoWorkspace)
}

func TestSessionsEnd(t *testing.T) {
	w := newWorld(t)
	w.staff("person@example.test", "staff")

	outcome := w.signIn("person@example.test")
	first := *outcome.Session
	second, _, err := w.accounts.Refresh(w.ctx, first.Refresh)
	w.must(err)
	_, err = w.accounts.Authenticate(w.ctx, first.Access, true)
	w.refused("access token from before the refresh", err, services.ErrNotSignedIn)
	_, err = w.accounts.Authenticate(w.ctx, second.Refresh, true)
	w.refused("refresh token as access token", err, services.ErrNotSignedIn)
	_, _, err = w.accounts.Refresh(w.ctx, first.Refresh)
	w.refused("copied refresh token", err, services.ErrNotSignedIn)
	_, err = w.accounts.Authenticate(w.ctx, second.Access, true)
	w.refused("session after a copied token", err, services.ErrNotSignedIn)
	if got := w.actions(); got[len(got)-1] != "ended_after_token_reuse" {
		t.Errorf("events = %v", got)
	}

	access := w.signIn("person@example.test").Session.Access
	w.clock.add(domain.AccessLifetime)
	_, err = w.accounts.Authenticate(w.ctx, access, true)
	w.refused("old access token", err, services.ErrNotSignedIn)

	// Refreshing is not activity, so an open tab does not keep the session alive.
	idle := *w.signIn("person@example.test").Session
	for range 6 {
		w.clock.add(9 * time.Minute)
		idle, _, err = w.accounts.Refresh(w.ctx, idle.Refresh)
		w.must(err)
		_, err = w.accounts.Authenticate(w.ctx, idle.Access, false)
		w.must(err)
	}
	w.clock.add(6 * time.Minute)
	_, err = w.accounts.Authenticate(w.ctx, idle.Access, true)
	w.refused("idle session", err, services.ErrNotSignedIn)
	_, _, err = w.accounts.Refresh(w.ctx, idle.Refresh)
	w.refused("refreshing an idle session", err, services.ErrNotSignedIn)

	// Even a busy session ends after 12 hours.
	busy := *w.signIn("person@example.test").Session
	for range 79 {
		w.clock.add(9 * time.Minute)
		busy, _, err = w.accounts.Refresh(w.ctx, busy.Refresh)
		w.must(err)
		_, err = w.accounts.Authenticate(w.ctx, busy.Access, true)
		w.must(err)
	}
	w.clock.add(9 * time.Minute)
	_, _, err = w.accounts.Refresh(w.ctx, busy.Refresh)
	w.refused("session after 12 hours", err, services.ErrNotSignedIn)

	one, two, three := w.signIn("person@example.test"), w.signIn("person@example.test"), w.signIn("person@example.test")
	w.must(w.accounts.SignOut(w.ctx, w.caller(one), false))
	_, err = w.accounts.Authenticate(w.ctx, one.Session.Access, true)
	w.refused("after signing out", err, services.ErrNotSignedIn)
	w.must(w.accounts.SignOut(w.ctx, w.caller(two), true))
	_, err = w.accounts.Authenticate(w.ctx, three.Session.Access, true)
	w.refused("after signing out everywhere", err, services.ErrNotSignedIn)
	_, _, err = w.accounts.Refresh(w.ctx, three.Session.Refresh)
	w.refused("refresh after signing out everywhere", err, services.ErrNotSignedIn)

	last := w.signIn("person@example.test")
	w.run("UPDATE core.users SET status = 'deactivated' WHERE email = 'person@example.test'")
	_, err = w.accounts.Authenticate(w.ctx, last.Session.Access, true)
	w.refused("deactivated person", err, services.ErrNotSignedIn)
}

func TestPasswordReset(t *testing.T) {
	w := newWorld(t)
	session, secret, _ := w.admin()
	sent := len(w.mail.emails)
	for _, one := range [][2]string{{w.address, "nobody@example.test"}, {"synthetic-nowhere", "admin@example.test"}, {w.address, "nobody"}} {
		w.accounts.RequestPasswordReset(w.ctx, one[0], one[1])
	}
	w.accounts.Close()
	if len(w.mail.emails) != sent {
		t.Fatal("an email was sent for an unknown account")
	}

	request := func() string {
		w.accounts.RequestPasswordReset(w.ctx, w.address, "Admin@example.test")
		return w.link("reset-password")
	}
	earlier, link := request(), ""
	link = request()
	w.refused("earlier link", w.accounts.ResetPassword(w.ctx, earlier, newPassword), services.ErrLinkNotValid)
	w.refused("short password", w.accounts.ResetPassword(w.ctx, link, "short"), domain.ErrInvalidPassword)
	_, err := w.accounts.AcceptInvitation(w.ctx, link, "Name", newPassword, agent)
	w.refused("reset link as an invitation", err, services.ErrLinkNotValid)
	challenged := w.signIn("admin@example.test")
	w.refused("challenge as a reset link", w.accounts.ResetPassword(w.ctx, challenged.Challenge, newPassword), services.ErrLinkNotValid)

	// The secret is right, but it belongs to another workspace.
	other := newWorld(t)
	moved := other.tenant.String() + link[strings.Index(link, "."):]
	w.refused("link moved to another workspace", w.accounts.ResetPassword(w.ctx, moved, newPassword), services.ErrLinkNotValid)

	w.run("UPDATE core.users SET failed_sign_ins = 10, locked_until = $1", w.clock.Now().Add(time.Minute))
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- w.accounts.ResetPassword(w.ctx, link, newPassword) }()
	}
	if a, b := <-results, <-results; (a == nil) == (b == nil) || !errors.Is(errors.Join(a, b), services.ErrLinkNotValid) {
		t.Errorf("one link used twice at once: %v and %v", a, b)
	}

	_, err = w.accounts.Authenticate(w.ctx, session.Session.Access, true)
	w.refused("session from before the reset", err, services.ErrNotSignedIn)
	_, err = w.accounts.EnterCode(w.ctx, challenged.Challenge, w.code(secret), agent)
	w.refused("challenge from before the reset", err, services.ErrSignInFailed)
	_, err = w.accounts.SignIn(w.ctx, w.address, "admin@example.test", password, agent)
	w.refused("old password", err, services.ErrSignInFailed)
	outcome, err := w.accounts.SignIn(w.ctx, w.address, "admin@example.test", newPassword, agent)
	if err != nil || outcome.Status != services.TwoFactorRequired {
		t.Errorf("new password: %+v, %v", outcome, err)
	}

	link = request()
	w.clock.add(domain.PasswordResetLifetime)
	w.refused("old link", w.accounts.ResetPassword(w.ctx, link, newPassword), services.ErrLinkNotValid)
}

func TestInvitationsEndAfterSevenDays(t *testing.T) {
	w := newWorld(t)
	w.accounts.RequestPasswordReset(w.ctx, w.address, "admin@example.test")
	w.accounts.Close()
	if len(w.mail.emails) != 1 {
		t.Error("someone who has not accepted got a reset link")
	}
	w.clock.add(domain.InvitationLifetime)
	_, _, err := w.accounts.Invitation(w.ctx, w.adminInvite)
	w.refused("old invitation", err, services.ErrLinkNotValid)
	_, err = w.accounts.AcceptInvitation(w.ctx, w.adminInvite, "Name", password, agent)
	w.refused("accepting an old invitation", err, services.ErrLinkNotValid)
}

func TestWhoCanResetTwoFactor(t *testing.T) {
	w := newWorld(t)
	signedIn, _, codes := w.admin()
	admin := w.caller(signedIn)
	staffID := w.staff("staff@example.test", "staff")
	staff := w.caller(w.signIn("staff@example.test"))
	secondID := w.staff("second@example.test", "tenant_admin")

	w.refused("by staff", w.accounts.ResetTwoFactor(w.ctx, staff, admin.UserID), services.ErrNotAllowed)
	w.refused("own", w.accounts.ResetTwoFactor(w.ctx, admin, admin.UserID), services.ErrOwnTwoFactor)
	w.refused("when it is off", w.accounts.ResetTwoFactor(w.ctx, admin, staffID), services.ErrTwoFactorIsOff)
	w.refused("of nobody", w.accounts.ResetTwoFactor(w.ctx, admin, uuid.New()), services.ErrNoSuchUser)
	other := newWorld(t)
	otherSession, _, _ := other.admin()
	w.refused("in another workspace", w.accounts.ResetTwoFactor(w.ctx, admin, other.caller(otherSession).UserID), services.ErrNoSuchUser)
	withoutCode := admin
	withoutCode.HasTwoFactor = false
	w.refused("by an admin without a second factor", w.accounts.ResetTwoFactor(w.ctx, withoutCode, staffID), services.ErrTwoFactorNeeded)

	// An admin who has not set it up cannot help, so an operator still can.
	operator := uuid.New()
	w.refused("operator, unknown email", w.accounts.ResetLastAdmin(w.ctx, operator, w.tenant, "staff@example.test"), services.ErrNoSuchUser)

	second, _, _ := w.setUp(w.signIn("second@example.test"))
	w.refused("operator, with another admin", w.accounts.ResetLastAdmin(w.ctx, operator, w.tenant, "admin@example.test"), services.ErrAnotherAdmin)

	// Two admins who reset each other at once: exactly one succeeds.
	secondCaller := w.caller(second)
	results := make(chan error, 2)
	go func() { results <- w.accounts.ResetTwoFactor(w.ctx, admin, secondID) }()
	go func() { results <- w.accounts.ResetTwoFactor(w.ctx, secondCaller, admin.UserID) }()
	if a, b := <-results, <-results; (a == nil) == (b == nil) {
		t.Fatalf("both at once: %v and %v", a, b)
	}

	left := "admin@example.test"
	if w.rows("SELECT (totp_enabled_at IS NULL)::text FROM core.users WHERE email = $1", left)[0] == "true" {
		left = "second@example.test"
	}
	w.must(w.accounts.ResetLastAdmin(w.ctx, operator, w.tenant, left))
	for _, session := range []services.Outcome{signedIn, second} {
		_, err := w.accounts.Authenticate(w.ctx, session.Session.Access, true)
		w.refused("session after a reset", err, services.ErrNotSignedIn)
	}
	again := w.signIn("admin@example.test")
	if again.Status != services.TwoFactorSetupRequired {
		t.Errorf("after a reset: %+v", again)
	}
	_, err := w.accounts.EnterRecoveryCode(w.ctx, again.Challenge, codes[0], agent)
	w.refused("recovery code from before the reset", err, services.ErrSignInFailed)
	if got := w.rows("SELECT count(*)::text FROM core.recovery_codes"); got[0] != "0" {
		t.Errorf("%s recovery codes are left", got[0])
	}
	by := w.rows("SELECT actor_type || ' ' || actor_id FROM events.event_log WHERE action = 'two_factor_reset' ORDER BY recorded_at, id")
	if len(by) != 2 || !strings.HasPrefix(by[0], "person ") || by[1] != "operator "+operator.String() {
		t.Errorf("recorded resets = %v", by)
	}
}
