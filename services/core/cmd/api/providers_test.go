//go:build integration

package main

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/swift-lab/swift-lab/services/core/internal/adapters/oidc"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/oidc/oidctest"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

func withGoogle(t *testing.T) (*client, *oidctest.Fake) {
	fake := oidctest.New(t)
	google := oidc.NewGoogle(fake.URL, oidctest.ClientID, oidctest.ClientSecret, origin+"/api/v1/auth/google/callback")
	return newClient(t, map[string]ports.IdentityProvider{"google": google}), fake
}

func (c *client) start(body fields) string {
	c.Helper()
	return expect[struct{ Location string }](c, c.send("POST", "/auth/google/start", body), 200).Location
}

// back follows the provider's way back, and returns the page where the browser lands.
func (c *client) back(query url.Values) *url.URL {
	c.Helper()
	response := c.send("GET", "/auth/google/callback?"+query.Encode(), nil)
	location := response.Header.Get("Location")
	if response.StatusCode != http.StatusFound || !strings.HasPrefix(location, origin+"/") {
		c.Fatalf("status %d to %q", response.StatusCode, location)
	}
	if c.cookies["__Secure-sl_provider"] != nil {
		c.Error("the sign-in can be used again")
	}
	page, err := url.Parse(location)
	if err != nil {
		c.Fatal(err)
	}
	return page
}

func (c *client) problem(page *url.URL, path, code string) {
	c.Helper()
	if query := page.Query(); page.Path != path || query.Get("problem") != code || query.Get("reference") == "" {
		c.Errorf("landed at %s, want %s with %s", page, path, code)
	}
}

func (c *client) invite(admin *client, email string, roles ...string) (token, id string) {
	c.Helper()
	list := []fields{}
	for _, role := range roles {
		list = append(list, fields{"role": role})
	}
	user := expect[api.User](admin, admin.send("POST", "/users", fields{"email": email, "name": "Invited Person", "kind": "staff", "roles": list}), 201)
	return regexp.MustCompile(`/invitation#(\S+)`).FindStringSubmatch((<-c.mail.emails).Text)[1], user.Id
}

func TestAcceptAndSignInWithGoogle(t *testing.T) {
	c, fake := withGoogle(t)
	admin, _ := c.person("admin@example.test", "tenant_admin")
	token, id := c.invite(admin, "new@example.test", "staff")

	person := c.browser()
	landed := person.back(fake.Approve(person.start(fields{"invitation": token, "returnPath": "/app?tab=mine"})))
	if landed.String() != origin+"/app?tab=mine" {
		t.Errorf("landed at %s", landed)
	}
	if user := expect[api.Session](person, person.send("GET", "/auth/session", nil), 200).User; user.Id != id || user.Name != "Invited Person" {
		t.Errorf("signed in as %+v", user)
	}
	person.fails(person.send("POST", "/auth/google/start", fields{"invitation": token}), 404, "not_found")

	again := c.browser()
	if landed := again.back(fake.Approve(again.start(fields{"workspace": " " + strings.ToUpper(c.address)}))); landed.Path != "/" {
		t.Errorf("landed at %s", landed)
	}
	expect[api.Session](again, again.send("GET", "/auth/session", nil), 200)
	again.fails(again.send("POST", "/auth/sign-in", c.details("new@example.test", password)), 401, "sign_in_failed")

	events := c.rows("SELECT action FROM events.event_log WHERE subject_id = '" + id + "' ORDER BY recorded_at, id")
	if !slices.Contains(events, "identity_linked") || !slices.Contains(events, "invitation_accepted") {
		t.Errorf("events = %v", events)
	}
	for _, text := range append(c.rows("SELECT to_jsonb(e)::text FROM events.event_log e"), c.log.String()) {
		if strings.Contains(text, "person-1") || strings.Contains(text, token) {
			t.Errorf("the provider's ID or the invitation is in %s", text)
		}
	}

	// A password reset gives them a password as well.
	again.nothing(again.send("POST", "/auth/password-reset", fields{"workspace": c.address, "email": "new@example.test"}), 202)
	reset := regexp.MustCompile(`/reset-password#(\S+)`).FindStringSubmatch((<-c.mail.emails).Text)[1]
	again.nothing(again.send("POST", "/auth/password-reset/confirm", fields{"token": reset, "newPassword": password}), 204)
	expect[api.SignInResult](again, again.send("POST", "/auth/sign-in", c.details("new@example.test", password)), 200)
	c.run("UPDATE core.users SET password_hash = NULL WHERE id = $1", id)

	// Deactivated and back: the account stays linked, and no new invitation is needed.
	expect[api.User](admin, admin.send("POST", "/users/"+id+"/deactivate", nil), 200)
	blocked := c.browser()
	blocked.problem(blocked.back(fake.Approve(blocked.start(fields{"workspace": c.address}))), "/sign-in", "sign_in_failed")
	if user := expect[api.User](admin, admin.send("POST", "/users/"+id+"/reactivate", nil), 200); user.Status != "active" {
		t.Errorf("status = %s", user.Status)
	}
	c.run("UPDATE core.users SET locked_until = now() + interval '1 minute' WHERE id = $1", id)
	blocked.problem(blocked.back(fake.Approve(blocked.start(fields{"workspace": c.address}))), "/sign-in", "sign_in_failed")
}

func TestGoogleDoesNotReplaceTwoFactor(t *testing.T) {
	c, fake := withGoogle(t)
	admin, _ := c.person("admin@example.test", "tenant_admin")
	token, id := c.invite(admin, "second@example.test", "tenant_admin")
	person := c.browser()
	landed := person.back(fake.Approve(person.start(fields{"invitation": token, "returnPath": "/admin?a=1&b=2"})))
	if query := landed.Query(); landed.Path != "/sign-in" || query.Get("next") != "two_factor_setup_required" || query.Get("returnPath") != "/admin?a=1&b=2" {
		t.Errorf("landed at %s", landed)
	}
	person.fails(person.send("GET", "/auth/session", nil), 401, "not_signed_in")
	expect[api.TwoFactorSetup](person, person.send("POST", "/auth/two-factor/setup", nil), 200)

	c.run("UPDATE core.users SET totp_enabled_at = now() WHERE id = $1", id)
	again := c.browser()
	landed = again.back(fake.Approve(again.start(fields{"workspace": c.address})))
	if landed.Query().Get("next") != "two_factor_required" || again.cookies["__Host-sl_access"] != nil {
		t.Errorf("landed at %s", landed)
	}
}

// Nothing but an invitation links an account, and nobody learns what exists.
func TestAnUnknownGoogleAccountGetsNowhere(t *testing.T) {
	c, fake := withGoogle(t)
	c.addPerson("person@example.test", "staff")
	for _, workspace := range []string{c.address, "no-such-workspace", "not a workspace"} {
		fake.Change = func(claims map[string]any) { claims["email"], claims["email_verified"] = "person@example.test", true }
		browser := c.browser()
		browser.problem(browser.back(fake.Approve(browser.start(fields{"workspace": workspace}))), "/sign-in", "sign_in_failed")
		if len(browser.cookies) != 0 {
			t.Errorf("%s: cookies = %v", workspace, browser.cookies)
		}
	}
	if linked := c.rows("SELECT id::text FROM core.external_identities"); len(linked) != 0 {
		t.Error("an account was linked without an invitation")
	}

	// One account cannot belong to two people, and a failed try leaves the invitation open.
	admin, _ := c.person("admin@example.test", "tenant_admin")
	first, _ := c.invite(admin, "first@example.test")
	second, _ := c.invite(admin, "second@example.test")
	browser := c.browser()
	browser.back(fake.Approve(browser.start(fields{"invitation": first})))
	browser.problem(browser.back(fake.Approve(browser.start(fields{"invitation": second}))), "/invitation", "already_exists")
	fake.Subject = "person-2"
	if landed := browser.back(fake.Approve(browser.start(fields{"invitation": second}))); landed.Path != "/" {
		t.Errorf("landed at %s", landed)
	}

	// In another workspace the same account is unknown.
	stranger := newClient(t, c.providers)
	stranger.problem(stranger.back(fake.Approve(stranger.start(fields{"workspace": stranger.address}))), "/sign-in", "sign_in_failed")
}

func TestTheWayBackIsChecked(t *testing.T) {
	c, fake := withGoogle(t)
	admin, _ := c.person("admin@example.test", "tenant_admin")
	token, _ := c.invite(admin, "new@example.test")
	browser := c.browser()
	browser.back(fake.Approve(browser.start(fields{"invitation": token})))
	start := func() (*client, url.Values) {
		browser := c.browser()
		return browser, fake.Approve(browser.start(fields{"workspace": c.address, "returnPath": "//evil.example"}))
	}

	browser, query := start()
	stranger := c.browser() // Someone is lured to the attacker's way back.
	stranger.problem(stranger.back(query), "/sign-in", "sign_in_failed")
	query.Set("state", "another")
	browser.problem(browser.back(query), "/sign-in", "sign_in_failed")

	browser, query = start() // Sent back as if from another provider.
	c.providers["microsoft"] = c.providers["google"]
	response := browser.send("GET", "/auth/microsoft/callback?"+query.Encode(), nil)
	delete(c.providers, "microsoft")
	if location := response.Header.Get("Location"); !strings.Contains(location, "problem=sign_in_failed") {
		t.Errorf("landed at %s", location)
	}

	browser, query = start()
	query.Del("code")
	browser.problem(browser.back(query), "/sign-in", "sign_in_failed")

	browser, query = start()
	browser.problem(browser.back(url.Values{"state": query["state"], "error": {"access_denied"}}), "/sign-in", "sign_in_cancelled")
	browser.problem(browser.back(query), "/sign-in", "sign_in_failed") // Used.

	browser, query = start()
	fake.Fail["/token"] = 503
	browser.problem(browser.back(query), "/sign-in", "dependency_unavailable")
	delete(fake.Fail, "/token")

	browser, query = start()
	if landed := browser.back(query); landed.String() != origin+"/" {
		t.Errorf("landed at %s", landed)
	}
	if text := c.log.String(); strings.Contains(text, query.Get("code")) || strings.Contains(text, query.Get("state")) {
		t.Error("the log holds the code or the state")
	}
}

func TestProvidersThatAreOff(t *testing.T) {
	type list struct{ Providers []string }
	c, _ := withGoogle(t)
	if got := expect[list](c, c.send("GET", "/auth/providers", nil), 200); !slices.Equal(got.Providers, []string{"google"}) {
		t.Errorf("providers = %v", got)
	}
	c.fails(c.send("POST", "/auth/microsoft/start", fields{"workspace": c.address}), 404, "not_found")
	c.fails(c.send("GET", "/auth/microsoft/callback", nil), 404, "not_found")
	for _, body := range []fields{{}, {"workspace": "a", "invitation": "b"}, {"workspace": ""}, {"invitation": strings.Repeat("x", 101)}} {
		c.fails(c.send("POST", "/auth/google/start", body), 422, "validation_failed")
	}
	none := newClient(t)
	if got := expect[list](none, none.send("GET", "/auth/providers", nil), 200); got.Providers == nil || len(got.Providers) != 0 {
		t.Errorf("providers = %v", got)
	}
}
