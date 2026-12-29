//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/postgrestest"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	eventservices "github.com/swift-lab/swift-lab/services/core/internal/modules/events/services"
	intakeservices "github.com/swift-lab/swift-lab/services/core/internal/modules/intake/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
	"github.com/swift-lab/swift-lab/services/core/internal/ports/portstest"
)

const (
	origin   = "https://swiftlab.example"
	password = "synthetic password 1"
)

type inbox struct{ emails chan ports.Email }

func (i inbox) Send(_ context.Context, email ports.Email) error {
	i.emails <- email
	return nil
}

// Counts, and never forgets.
type counter struct {
	mutex sync.Mutex
	uses  map[string]int
}

func (c *counter) Use(_ context.Context, key string, limit int, window time.Duration) ports.Allowance {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.uses[key]++
	uses := c.uses[key]
	return ports.Allowance{Allowed: uses <= limit, Limit: limit, Remaining: max(limit-uses, 0), Reset: window}
}

func (c *counter) UseIfUp(ctx context.Context, key string, limit int, window time.Duration) ports.Allowance {
	return c.Use(ctx, key, limit, window)
}

type client struct {
	*testing.T
	database  *postgres.Database
	handler   http.Handler
	log       *bytes.Buffer
	cookies   map[string]*http.Cookie
	tenant    uuid.UUID
	address   string
	mail      inbox
	router    chi.Router
	accounts  *services.Accounts
	providers map[string]ports.IdentityProvider
	files     *portstest.Files
	scanner   *portstest.Scanner
	documents *intakeservices.Documents
	limiter   *counter
	// key is the Idempotency-Key. When it is empty, every change gets a new one. "none" sends none.
	key string
}

func newClient(t *testing.T, providers ...map[string]ports.IdentityProvider) *client {
	t.Helper()
	providers = append(providers, nil)
	database := postgrestest.Open(t)
	tenant, _ := postgrestest.TwoTenants(t, database)
	box, err := domain.NewSecretBox(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	mail := inbox{make(chan ports.Email, 100)}
	log, clock := new(bytes.Buffer), platform.SystemClock{}
	logger := platform.NewLogger(log, "test")
	events := eventservices.NewRecorder(clock)
	accounts := services.NewAccounts(database, clock, events, mail, box, providers[0], origin, logger)
	t.Cleanup(accounts.Close)
	router := chi.NewRouter()
	router.Use(platform.Requests(logger))
	limiter := &counter{uses: map[string]int{}}
	files, scanner := portstest.NewFiles(), &portstest.Scanner{}
	documents := newDocuments(database, events, accounts, files, scanner, clock, logger)
	router.Route("/api/v1", publicAPI{
		publicURL: origin, database: database, accounts: accounts, events: events, limiter: limiter, documents: documents, logger: logger,
	}.register)
	c := &client{T: t, database: database, handler: router, log: log, cookies: map[string]*http.Cookie{}, tenant: tenant, mail: mail, router: router, accounts: accounts, providers: providers[0], files: files, scanner: scanner, documents: documents, limiter: limiter}
	c.inTenant(func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(), "SELECT slug FROM core.tenants").Scan(&c.address)
	})
	return c
}

func (c *client) inTenant(work func(pgx.Tx) error) {
	c.Helper()
	if err := c.database.InTenant(c.Context(), c.tenant, work); err != nil {
		c.Fatal(err)
	}
}

func (c *client) addPerson(email, role string) (id string) {
	c.Helper()
	id = uuid.NewV7().String()
	c.inTenant(func(tx pgx.Tx) error {
		_, err := tx.Exec(c.Context(), `INSERT INTO core.users (tenant_id, id, kind, email, name, status, password_hash)
			VALUES ($1, $2, 'staff', $3, 'Synthetic Person', 'active', $4)`, c.tenant.String(), id, email, domain.HashPassword(password))
		if err != nil {
			return err
		}
		_, err = tx.Exec(c.Context(), `INSERT INTO core.role_assignments (tenant_id, id, user_id, role)
			VALUES ($1, gen_random_uuid(), $2, $3)`, c.tenant.String(), id, role)
		return err
	})
	return id
}

// send behaves like a browser: it keeps cookies and returns only those that belong to the path.
func (c *client) send(method, path string, body any) *http.Response {
	c.Helper()
	var content io.Reader
	if body != nil {
		text, err := json.Marshal(body)
		if err != nil {
			c.Fatal(err)
		}
		content = bytes.NewReader(text)
	}
	request := httptest.NewRequest(method, "/api/v1"+path, content)
	request.Header.Set("Origin", origin)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	switch {
	case c.key == "" && method != http.MethodGet:
		request.Header.Set("Idempotency-Key", uuid.New().String())
	case c.key != "none" && method != http.MethodGet:
		request.Header.Set("Idempotency-Key", c.key)
	}
	for _, cookie := range c.cookies {
		if strings.HasPrefix(request.URL.Path, cookie.Path) {
			request.AddCookie(&http.Cookie{Name: cookie.Name, Value: cookie.Value})
		}
	}
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	response := recorder.Result()
	for _, cookie := range response.Cookies() {
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite < http.SameSiteLaxMode || cookie.Domain != "" {
			c.Errorf("%s is not protected: %s", cookie.Name, cookie)
		}
		if strings.HasPrefix(cookie.Name, "__Host-") != (cookie.Path == "/") {
			c.Errorf("%s has the path %s", cookie.Name, cookie.Path)
		}
		// The browser sends a strict cookie neither after a link in an email nor on the way back from Google.
		if arrives := cookie.Name == "__Host-sl_access" || cookie.Name == "__Secure-sl_provider"; arrives != (cookie.SameSite == http.SameSiteLaxMode) {
			c.Errorf("%s has the wrong SameSite rule: %s", cookie.Name, cookie)
		}
		if cookie.MaxAge < 0 {
			delete(c.cookies, cookie.Name)
		} else {
			c.cookies[cookie.Name] = cookie
		}
	}
	return response
}

// expect checks the status, and reads the answer strictly as the type from the contract.
func expect[T any](c *client, response *http.Response, status int) (answer T) {
	c.Helper()
	text, err := io.ReadAll(response.Body)
	if err != nil {
		c.Fatal(err)
	}
	if response.StatusCode != status {
		c.Fatalf("status %d, want %d: %s", response.StatusCode, status, text)
	}
	for _, cookie := range c.cookies {
		if _, secret, isToken := strings.Cut(cookie.Value, "."); isToken && strings.Contains(string(text), secret) {
			c.Errorf("%s is in the answer", cookie.Name)
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&answer); err != nil {
		c.Fatalf("answer %s: %v", text, err)
	}
	return answer
}

func (c *client) fails(response *http.Response, status int, code string) api.Error {
	c.Helper()
	answer := expect[api.Error](c, response, status)
	if answer.Code != code || answer.RequestId != response.Header.Get("X-Request-Id") {
		c.Errorf("answer = %+v, want %s", answer, code)
	}
	return answer
}

func (c *client) nothing(response *http.Response, status int) {
	c.Helper()
	if text, _ := io.ReadAll(response.Body); response.StatusCode != status || len(text) > 0 {
		c.Fatalf("status %d %s, want %d", response.StatusCode, text, status)
	}
}

type fields map[string]any

func (c *client) details(email, password string) fields {
	return fields{"workspace": c.address, "email": email, "password": password}
}

func TestSignInRefreshAndSignOut(t *testing.T) {
	c := newClient(t)
	id := c.addPerson("person@example.test", "process_owner")
	c.fails(c.send("GET", "/auth/session", nil), 401, "not_signed_in")

	result := expect[api.SignInResult](c, c.send("POST", "/auth/sign-in", c.details("person@example.test", password)), 200)
	if result.Status != "signed_in" || len(c.cookies) != 2 {
		t.Fatalf("result %v, cookies %v", result, c.cookies)
	}
	session := expect[api.Session](c, c.send("GET", "/auth/session", nil), 200)
	if session.User.Id != id || session.Tenant.Id != c.tenant.String() || len(session.Roles) != 1 || !session.Roles[0].Role.Valid() ||
		len(session.Areas) != 2 || session.Areas[1] != api.Studio || session.User.TimeZone == "" {
		t.Errorf("session = %+v", session)
	}

	before := c.cookies["__Host-sl_access"].Value
	expect[api.Session](c, c.send("POST", "/auth/refresh", nil), 200)
	if c.cookies["__Host-sl_access"].Value == before {
		t.Error("the access token was not replaced")
	}
	c.fails(c.send("POST", "/auth/sign-out", fields{}), 422, "validation_failed")
	c.nothing(c.send("POST", "/auth/sign-out", fields{"everywhere": false}), 204)
	if len(c.cookies) != 0 {
		t.Errorf("cookies after signing out: %v", c.cookies)
	}
	c.cookies["__Host-sl_access"] = &http.Cookie{Name: "__Host-sl_access", Value: before, Path: "/"}
	c.fails(c.send("GET", "/auth/session", nil), 401, "session_expired")
}

func TestRefusalsLookTheSameAndLimitsApply(t *testing.T) {
	c := newClient(t)
	c.addPerson("person@example.test", "staff")
	var seen []string
	for _, body := range []fields{
		c.details("person@example.test", "wrong"),
		c.details("nobody@example.test", password),
		{"workspace": "synthetic-nowhere", "email": "person@example.test", "password": password},
	} {
		answer := c.fails(c.send("POST", "/auth/sign-in", body), 401, "sign_in_failed")
		seen = append(seen, answer.Message)
	}
	if seen[0] != seen[1] || seen[1] != seen[2] {
		t.Errorf("answers differ: %q", seen)
	}

	// The limit counts the address of a person, whether or not they exist and however it is typed.
	for _, email := range []string{"person@example.test", "nobody@example.test"} {
		for range 9 {
			c.fails(c.send("POST", "/auth/sign-in", c.details(strings.ToUpper(email), "wrong")), 401, "sign_in_failed")
		}
		response := c.send("POST", "/auth/sign-in", c.details(email, "wrong"))
		c.fails(response, 429, "rate_limited")
		if response.Header.Get("Retry-After") != "900" || response.Header.Get("RateLimit-Remaining") != "0" {
			t.Errorf("headers = %v", response.Header)
		}
	}

	for range 3 {
		c.nothing(c.send("POST", "/auth/password-reset", fields{"workspace": c.address, "email": "nobody@example.test"}), 202)
	}
	c.fails(c.send("POST", "/auth/password-reset", fields{"workspace": c.address, "email": "nobody@example.test"}), 429, "rate_limited")
}

func TestWrongRequestsAreRefused(t *testing.T) {
	c := newClient(t)
	c.addPerson("person@example.test", "staff")
	for name, body := range map[string]fields{
		"no workspace": {"email": "person@example.test", "password": password},
		"no email":     {"workspace": c.address, "password": password},
		"no password":  {"workspace": c.address, "email": "person@example.test"},
		"too long":     c.details("person@example.test", strings.Repeat("a", 201)),
	} {
		if answer := c.fails(c.send("POST", "/auth/sign-in", body), 422, "validation_failed"); len(answer.Details) != 1 {
			t.Errorf("%s: %+v", name, answer)
		}
	}
	unknown := c.details("person@example.test", password)
	unknown["tenantId"] = c.tenant.String()
	c.fails(c.send("POST", "/auth/sign-in", unknown), 400, "bad_request")

	c.fails(c.send("POST", "/auth/two-factor", fields{"code": "12345"}), 422, "validation_failed")
	c.fails(c.send("POST", "/auth/two-factor", fields{"code": "123456"}), 401, "sign_in_failed")
	c.fails(c.send("POST", "/auth/two-factor/recovery", fields{"recoveryCode": "AAAA-AAAA-AAAA-AAAA"}), 401, "sign_in_failed")
	c.fails(c.send("POST", "/auth/two-factor/setup", nil), 401, "not_signed_in")
	c.fails(c.send("POST", "/auth/refresh", nil), 401, "not_signed_in")
	c.fails(c.send("POST", "/auth/password-reset/confirm", fields{"token": "x", "newPassword": password}), 422, "link_not_valid")
	c.fails(c.send("POST", "/auth/password-reset/confirm", fields{"token": "x", "newPassword": "short"}), 422, "validation_failed")

	token := c.tenant.String() + "." + strings.Repeat("s", 42) + "A"
	c.fails(c.send("GET", "/auth/invitations/"+token, nil), 404, "not_found")
	c.fails(c.send("POST", "/auth/invitations/"+token+"/accept", fields{"name": "A", "password": password}), 404, "not_found")
	log := c.log.String()
	for what, secret := range map[string]string{"token": strings.Repeat("s", 42), "password": password, "email": "person@example.test"} {
		if strings.Contains(log, secret) {
			t.Errorf("the %s was logged", what)
		}
	}
}

func TestLockoutIsShownOnlyAtTheCodeStep(t *testing.T) {
	c := newClient(t)
	c.addPerson("person@example.test", "tenant_admin")
	expect[api.SignInResult](c, c.send("POST", "/auth/sign-in", c.details("person@example.test", password)), 200)
	c.inTenant(func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), "UPDATE core.users SET locked_until = now() + interval '90 seconds'")
		return err
	})
	response := c.send("POST", "/auth/two-factor", fields{"code": "123456"})
	answer := c.fails(response, 429, "account_locked")
	if answer.Message != "Too many attempts. Try again in 2 minutes." || response.Header.Get("Retry-After") == "" {
		t.Errorf("answer = %+v, headers = %v", answer, response.Header)
	}
	c.fails(c.send("POST", "/auth/two-factor/recovery", fields{"recoveryCode": "AAAA-AAAA-AAAA-AAAA"}), 429, "account_locked")
	c.fails(c.send("POST", "/auth/sign-in", c.details("person@example.test", password)), 401, "sign_in_failed")
}

func TestCompanyNameOverHTTP(t *testing.T) {
	c := newClient(t)
	found := expect[struct{ CompanyName string }](c, c.send("GET", "/auth/workspaces/"+c.address, nil), 200)
	if found.CompanyName == "" {
		t.Error("no company name")
	}
	for range 59 {
		c.fails(c.send("GET", "/auth/workspaces/synthetic-nowhere", nil), 404, "not_found")
	}
	c.fails(c.send("GET", "/auth/workspaces/"+c.address, nil), 429, "rate_limited")
}

func TestTwoFactorOverHTTP(t *testing.T) {
	c := newClient(t)
	c.addPerson("admin@example.test", "tenant_admin")
	staff := c.addPerson("staff@example.test", "staff")
	reset := "/users/" + staff + "/two-factor-reset"
	c.fails(c.send("POST", reset, nil), 401, "not_signed_in")

	result := expect[api.SignInResult](c, c.send("POST", "/auth/sign-in", c.details("admin@example.test", password)), 200)
	if result.Status != "two_factor_setup_required" || len(c.cookies) != 1 {
		t.Fatalf("result %v, cookies %v", result, c.cookies)
	}
	c.fails(c.send("GET", "/auth/session", nil), 401, "not_signed_in")
	setup := expect[api.TwoFactorSetup](c, c.send("POST", "/auth/two-factor/setup", nil), 200)
	if !strings.HasPrefix(setup.OtpauthUri, "otpauth://totp/") || !strings.Contains(setup.OtpauthUri, setup.Secret) {
		t.Errorf("setup = %+v", setup)
	}

	expect[api.SignInResult](c, c.send("POST", "/auth/sign-in", c.details("staff@example.test", password)), 200)
	if _, left := c.cookies["__Secure-sl_challenge"]; left {
		t.Error("the challenge outlived the sign-in")
	}
	c.fails(c.send("POST", reset, nil), 403, "not_allowed")
	c.fails(c.send("POST", "/users/nonsense/two-factor-reset", nil), 403, "not_allowed")
	expect[api.TwoFactorSetup](c, c.send("POST", "/auth/two-factor/setup", nil), 200)
	c.fails(c.send("POST", "/auth/two-factor/confirm", fields{"code": "abcdef"}), 422, "validation_failed")
}
