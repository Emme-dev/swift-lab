// Package oidc signs people in at Google and Microsoft with OpenID Connect.
package oidc

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
	"golang.org/x/oauth2"
)

const (
	timeLimit     = 5 * time.Second
	tries         = 2
	longestID     = 255
	googleIssuer  = "https://accounts.google.com"
	microsoftHost = "https://login.microsoftonline.com"
)

// Provider is Google or Microsoft.
type Provider struct {
	client *http.Client
	config oauth2.Config
	// settingsAt is where the provider publishes its addresses and keys.
	settingsAt string
	// readIssuer returns what makes a person's ID unique, or false if the issuer is wrong.
	readIssuer func(issuer string) (prefix string, ok bool)

	mutex sync.Mutex
	known *oidc.Provider
}

// FromSettings returns the providers whose keys are set. Having only half of a pair is a mistake.
func FromSettings(publicURL string) (map[string]ports.IdentityProvider, error) {
	providers := map[string]ports.IdentityProvider{}
	for name, create := range map[string]func(id, secret, callback string) *Provider{
		"google":    func(id, secret, callback string) *Provider { return NewGoogle(googleIssuer, id, secret, callback) },
		"microsoft": func(id, secret, callback string) *Provider { return NewMicrosoft(microsoftHost, id, secret, callback) },
	} {
		prefix := strings.ToUpper(name)
		id, secret := os.Getenv(prefix+"_CLIENT_ID"), os.Getenv(prefix+"_CLIENT_SECRET")
		if id == "" && secret == "" {
			continue
		}
		if id == "" || secret == "" {
			return nil, fmt.Errorf("set both %s_CLIENT_ID and %s_CLIENT_SECRET, or neither", prefix, prefix)
		}
		providers[name] = create(id, secret, strings.TrimRight(publicURL, "/")+"/api/v1/auth/"+name+"/callback")
	}
	return providers, nil
}

// NewGoogle takes the issuer, so that tests can use their own.
func NewGoogle(issuer, id, secret, callback string) *Provider {
	return newProvider(issuer, id, secret, callback, func(found string) (string, bool) { return "", found == issuer })
}

// NewMicrosoft accepts every organisation and personal accounts. Each organisation is an issuer of its own, and a person's ID is unique only inside it.
// The keys are shared. That is safe here, because the answer comes straight from Microsoft and not
// through the browser.
func NewMicrosoft(host, id, secret, callback string) *Provider {
	return newProvider(host+"/common/v2.0", id, secret, callback, func(found string) (string, bool) {
		organisation, isOurs := strings.CutPrefix(found, host+"/")
		organisation, isV2 := strings.CutSuffix(organisation, "/v2.0")
		parsed, err := uuid.Parse(organisation)
		return organisation + "/", isOurs && isV2 && err == nil && parsed.String() == organisation
	})
}

func newProvider(settingsAt, id, secret, callback string, readIssuer func(string) (string, bool)) *Provider {
	return &Provider{
		client: &http.Client{Timeout: timeLimit}, settingsAt: settingsAt, readIssuer: readIssuer,
		// Only "openid": we need no name, email address or picture.
		config: oauth2.Config{ClientID: id, ClientSecret: secret, RedirectURL: callback, Scopes: []string{oidc.ScopeOpenID}},
	}
}

// settings asks the provider for its addresses once. It is asked at the first sign-in, so the core
// starts without it.
func (p *Provider) settings(ctx context.Context) (*oidc.Provider, error) {
	p.mutex.Lock()
	known := p.known
	p.mutex.Unlock()
	if known != nil {
		return known, nil
	}
	// The issuer in the answer is checked for each person instead, in Identify.
	ctx = oidc.InsecureIssuerURLContext(oidc.ClientContext(ctx, p.client), p.settingsAt)
	var err error
	for range tries {
		if known, err = oidc.NewProvider(ctx, p.settingsAt); err == nil {
			p.mutex.Lock()
			defer p.mutex.Unlock()
			p.known = known
			return known, nil
		}
	}
	return nil, fmt.Errorf("read the provider's settings: %w", err)
}

func (p *Provider) withEndpoint(found *oidc.Provider) *oauth2.Config {
	config := p.config
	config.Endpoint = found.Endpoint()
	config.Endpoint.AuthStyle = oauth2.AuthStyleInParams // Trying both ways would use the code twice.
	return &config
}

// Address is where the browser continues. People choose an account each time, because an office
// computer is often shared.
func (p *Provider) Address(ctx context.Context, secrets ports.SignInSecrets) (string, error) {
	found, err := p.settings(ctx)
	if err != nil {
		return "", err
	}
	return p.withEndpoint(found).AuthCodeURL(secrets.State, oidc.Nonce(secrets.Nonce),
		oauth2.S256ChallengeOption(secrets.Verifier), oauth2.SetAuthURLParam("prompt", "select_account")), nil
}

// Identify exchanges the code, and checks the signature, issuer, audience, time and nonce of the answer.
func (p *Provider) Identify(ctx context.Context, code string, secrets ports.SignInSecrets) (string, error) {
	found, err := p.settings(ctx)
	if err != nil {
		return "", err
	}
	ctx = oidc.ClientContext(ctx, p.client)
	answer, err := p.withEndpoint(found).Exchange(ctx, code, oauth2.VerifierOption(secrets.Verifier))
	if err != nil {
		return "", explain(err)
	}
	raw, ok := answer.Extra("id_token").(string)
	if !ok {
		return "", errors.New("the provider sent no ID token")
	}
	token, err := found.Verifier(&oidc.Config{
		ClientID: p.config.ClientID, SupportedSigningAlgs: []string{oidc.RS256}, SkipIssuerCheck: true, // Checked below.
	}).Verify(ctx, raw)
	if err != nil {
		if strings.Contains(err.Error(), "fetching keys") { // The library has no error type for this.
			return "", fmt.Errorf("read the provider's keys: %w", err)
		}
		return "", fmt.Errorf("%w: %w", ports.ErrIdentityRefused, err)
	}
	prefix, ok := p.readIssuer(token.Issuer)
	switch {
	case !ok:
		return "", fmt.Errorf("%w: wrong issuer", ports.ErrIdentityRefused)
	case secrets.Nonce == "" || subtle.ConstantTimeCompare([]byte(token.Nonce), []byte(secrets.Nonce)) != 1:
		return "", fmt.Errorf("%w: wrong nonce", ports.ErrIdentityRefused)
	case token.Subject == "" || len(token.Subject) > longestID:
		return "", fmt.Errorf("%w: unusable ID", ports.ErrIdentityRefused)
	}
	return prefix + token.Subject, nil
}

// explain keeps the provider's reply out of the error, because it may hold a token.
func explain(err error) error {
	var refusal *oauth2.RetrieveError
	if !errors.As(err, &refusal) {
		return fmt.Errorf("exchange the code: %w", err)
	}
	if refusal.ErrorCode == "invalid_grant" {
		return fmt.Errorf("%w: the code is not valid", ports.ErrIdentityRefused)
	}
	return fmt.Errorf("exchange the code: status %d, %q", refusal.Response.StatusCode, refusal.ErrorCode)
}
