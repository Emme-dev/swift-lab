package oidc

import (
	"errors"
	"strings"
	"testing"

	"github.com/swift-lab/swift-lab/services/core/internal/adapters/oidc/oidctest"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const (
	callback     = "https://swiftlab.example/callback"
	organisation = "11111111-2222-4333-8444-555555555555"
)

func signIn(t *testing.T, fake *oidctest.Fake, provider *Provider) (string, error) {
	t.Helper()
	secrets := domain.NewSignInSecrets()
	address, err := provider.Address(t.Context(), secrets)
	if err != nil {
		t.Fatal(err)
	}
	return provider.Identify(t.Context(), fake.Approve(address).Get("code"), secrets)
}

func google(fake *oidctest.Fake) *Provider {
	return NewGoogle(fake.URL, oidctest.ClientID, oidctest.ClientSecret, callback)
}

func TestGoogleIdentifiesAPerson(t *testing.T) {
	fake := oidctest.New(t)
	provider := google(fake)
	for range 2 {
		if got, err := signIn(t, fake, provider); err != nil || got != "person-1" {
			t.Errorf("person = %q, %v", got, err)
		}
	}
	if fake.Asked["/.well-known/openid-configuration"] != 1 || fake.Asked["/keys"] != 1 {
		t.Errorf("settings and keys were read again: %v", fake.Asked)
	}
}

func TestAPersonAtMicrosoftBelongsToAnOrganisation(t *testing.T) {
	fake := oidctest.New(t)
	provider := NewMicrosoft(fake.URL, oidctest.ClientID, oidctest.ClientSecret, callback)
	fake.Issuer = fake.URL + "/" + organisation + "/v2.0"
	if got, err := signIn(t, fake, provider); err != nil || got != organisation+"/person-1" {
		t.Errorf("person = %q, %v", got, err)
	}
	for _, issuer := range []string{
		fake.URL, fake.URL + "/common/v2.0", fake.URL + "/{tenantid}/v2.0", fake.URL + "/" + organisation,
		"https://other.example/" + organisation + "/v2.0", fake.URL + "/" + strings.ReplaceAll(organisation, "-", "") + "/v2.0",
	} {
		fake.Issuer = issuer
		if got, err := signIn(t, fake, provider); !errors.Is(err, ports.ErrIdentityRefused) {
			t.Errorf("%s: %q, %v", issuer, got, err)
		}
	}
}

func TestAWrongAnswerProvesNothing(t *testing.T) {
	for name, spoil := range map[string]func(*oidctest.Fake){
		"issuer": func(f *oidctest.Fake) {
			f.Change = func(claims map[string]any) { claims["iss"] = "https://other.example" }
		},
		"audience": func(f *oidctest.Fake) { f.Change = func(claims map[string]any) { claims["aud"] = "another-app" } },
		"nonce":    func(f *oidctest.Fake) { f.Change = func(claims map[string]any) { claims["nonce"] = "another" } },
		"no nonce": func(f *oidctest.Fake) { f.Change = func(claims map[string]any) { delete(claims, "nonce") } },
		"expired":  func(f *oidctest.Fake) { f.Change = func(claims map[string]any) { claims["exp"] = 1000 } },
		"no ID":    func(f *oidctest.Fake) { f.Change = func(claims map[string]any) { claims["sub"] = "" } },
		"long ID": func(f *oidctest.Fake) {
			f.Change = func(claims map[string]any) { claims["sub"] = strings.Repeat("x", 256) }
		},
		"key": func(f *oidctest.Fake) { f.SignWith = oidctest.NewKey(f.T) },
	} {
		fake := oidctest.New(t)
		spoil(fake)
		if got, err := signIn(t, fake, google(fake)); !errors.Is(err, ports.ErrIdentityRefused) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}

func TestACodeWorksOnceAndOnlyWithItsVerifier(t *testing.T) {
	fake := oidctest.New(t)
	provider, secrets := google(fake), domain.NewSignInSecrets()
	address, err := provider.Address(t.Context(), secrets)
	if err != nil {
		t.Fatal(err)
	}
	code := fake.Approve(address).Get("code")
	if _, err := provider.Identify(t.Context(), code, secrets); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Identify(t.Context(), code, secrets); !errors.Is(err, ports.ErrIdentityRefused) {
		t.Errorf("second use: %v", err)
	}
	stolen, other := fake.Approve(address).Get("code"), secrets
	other.Verifier = domain.NewSignInSecrets().Verifier
	if _, err := provider.Identify(t.Context(), stolen, other); !errors.Is(err, ports.ErrIdentityRefused) {
		t.Errorf("another verifier: %v", err)
	}
}

// Trouble at the provider, or wrong keys, must not look like a mistake of the person.
func TestTroubleAtTheProvider(t *testing.T) {
	fake := oidctest.New(t)
	provider := google(fake)
	const settings = "/.well-known/openid-configuration"
	fake.Fail[settings] = 503
	if _, err := provider.Address(t.Context(), domain.NewSignInSecrets()); err == nil || fake.Asked[settings] != 2 {
		t.Errorf("error = %v after %d tries", err, fake.Asked[settings])
	}
	delete(fake.Fail, settings) // It comes back without a restart.
	for _, path := range []string{"/token", "/keys"} {
		fake.Fail[path] = 503
		if _, err := signIn(t, fake, provider); err == nil || errors.Is(err, ports.ErrIdentityRefused) || fake.Asked[path] != 1 {
			t.Errorf("%s: %v after %d tries", path, err, fake.Asked[path])
		}
		delete(fake.Fail, path)
	}
	wrongKeys := NewGoogle(fake.URL, oidctest.ClientID, "synthetic-wrong-secret", callback)
	_, err := signIn(t, fake, wrongKeys)
	if err == nil || errors.Is(err, ports.ErrIdentityRefused) || !strings.Contains(err.Error(), "invalid_client") || strings.Contains(err.Error(), "wrong-secret") {
		t.Errorf("wrong keys: %v", err)
	}
}

func TestSettingsComeInPairs(t *testing.T) {
	for _, name := range []string{"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "MICROSOFT_CLIENT_ID", "MICROSOFT_CLIENT_SECRET"} {
		t.Setenv(name, "")
	}
	if got, err := FromSettings(callback); err != nil || len(got) != 0 {
		t.Errorf("without keys: %v, %v", got, err)
	}
	t.Setenv("GOOGLE_CLIENT_ID", "synthetic")
	if _, err := FromSettings(callback); err == nil {
		t.Error("half of a pair was accepted")
	}
	t.Setenv("GOOGLE_CLIENT_SECRET", "synthetic-secret")
	got, err := FromSettings("https://swiftlab.example/")
	if err != nil || len(got) != 1 {
		t.Fatalf("with keys: %v, %v", got, err)
	}
	if address := got["google"].(*Provider).config.RedirectURL; address != "https://swiftlab.example/api/v1/auth/google/callback" {
		t.Errorf("return address = %s", address)
	}
}
