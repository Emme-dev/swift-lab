// Package oidctest is a sign-in provider for tests. It is as strict as Google and Microsoft.
package oidctest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// What the fake expects. They are synthetic.
const (
	ClientID     = "synthetic-client"
	ClientSecret = "synthetic-client-secret"
)

// Fake is a provider with one signing key.
type Fake struct {
	*testing.T
	URL string
	// Subject is the person who signs in next.
	Subject string
	// Issuer of the ID token. Google uses its own address.
	Issuer string
	// Change may spoil the ID token.
	Change func(claims map[string]any)
	// SignWith replaces the published key.
	SignWith *rsa.PrivateKey
	// Fail makes an endpoint answer with this status, by path.
	Fail map[string]int
	// Asked counts requests by path.
	Asked map[string]int

	mutex sync.Mutex
	key   *rsa.PrivateKey
	codes map[string]url.Values
}

// New starts a provider that ends with the test.
func New(t *testing.T) *Fake {
	t.Helper()
	f := &Fake{T: t, key: NewKey(t), codes: map[string]url.Values{}, Fail: map[string]int{}, Asked: map[string]int{}, Subject: "person-1"}
	f.SignWith = f.key
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	f.URL, f.Issuer = server.URL, server.URL
	return f
}

// NewKey returns a signing key.
func NewKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	path := strings.TrimPrefix(r.URL.Path, "/common/v2.0")
	f.Asked[path]++
	if status := f.Fail[path]; status != 0 {
		w.WriteHeader(status)
		return
	}
	switch path {
	case "/.well-known/openid-configuration":
		answer(w, http.StatusOK, map[string]any{
			"issuer": f.Issuer, "authorization_endpoint": f.URL + "/authorize", "token_endpoint": f.URL + "/token",
			"jwks_uri": f.URL + "/keys", "id_token_signing_alg_values_supported": []string{"RS256", "ES256"},
		})
	case "/keys":
		answer(w, http.StatusOK, map[string]any{"keys": []any{map[string]string{
			"kty": "RSA", "use": "sig", "alg": "RS256", "kid": "synthetic", "n": encode(f.key.N.Bytes()),
			"e": encode(big.NewInt(int64(f.key.E)).Bytes()),
		}}})
	case "/token":
		f.exchange(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// Approve plays the person who signs in at the provider. It returns the query of the way back.
func (f *Fake) Approve(address string) url.Values {
	f.Helper()
	asked, err := url.Parse(address)
	if err != nil || !strings.HasPrefix(address, f.URL+"/authorize?") {
		f.Fatalf("the browser was sent to %s, %v", address, err)
	}
	query := asked.Query()
	for name, want := range map[string]string{
		"response_type": "code", "client_id": ClientID, "scope": "openid", "code_challenge_method": "S256", "prompt": "select_account",
	} {
		if query.Get(name) != want {
			f.Errorf("%s = %q, want %q", name, query.Get(name), want)
		}
	}
	for _, name := range []string{"state", "nonce", "code_challenge"} {
		if len(query.Get(name)) != 43 {
			f.Errorf("%s = %q", name, query.Get(name))
		}
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	code := rand.Text()
	query.Set("subject", f.Subject)
	f.codes[code] = query
	return url.Values{"state": {query.Get("state")}, "code": {code}}
}

func (f *Fake) exchange(w http.ResponseWriter, r *http.Request) {
	if r.FormValue("client_id") != ClientID || r.FormValue("client_secret") != ClientSecret {
		answer(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}
	asked := f.codes[r.FormValue("code")]
	delete(f.codes, r.FormValue("code"))
	challenge := sha256.Sum256([]byte(r.FormValue("code_verifier")))
	if asked == nil || asked.Get("redirect_uri") != r.FormValue("redirect_uri") || asked.Get("code_challenge") != encode(challenge[:]) {
		answer(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	claims := map[string]any{
		"iss": f.Issuer, "aud": ClientID, "sub": asked.Get("subject"), "nonce": asked.Get("nonce"),
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	if f.Change != nil {
		f.Change(claims)
	}
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "synthetic"})
	body, _ := json.Marshal(claims)
	signed := encode(header) + "." + encode(body)
	sum := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(nil, f.SignWith, crypto.SHA256, sum[:])
	if err != nil {
		f.Error(err)
	}
	answer(w, http.StatusOK, map[string]any{
		"access_token": "synthetic", "token_type": "Bearer", "expires_in": 3600, "id_token": signed + "." + encode(signature),
	})
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func encode(content []byte) string { return base64.RawURLEncoding.EncodeToString(content) }
