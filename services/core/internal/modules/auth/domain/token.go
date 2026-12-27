// Package domain holds the rules for accounts and sign-in.
package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"time"
	"uuid"

	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// How long each secret works.
const (
	InvitationLifetime    = 7 * 24 * time.Hour
	PasswordResetLifetime = time.Hour
	ChallengeLifetime     = 5 * time.Minute
	AccessLifetime        = 10 * time.Minute
	SessionIdleLimit      = time.Hour
	SessionLifetime       = 12 * time.Hour
)

const secretBytes = 32

// NewSignInSecrets returns the random values for one sign-in at a provider.
func NewSignInSecrets() ports.SignInSecrets {
	random := func() string {
		secret := make([]byte, secretBytes)
		rand.Read(secret)
		return base64.RawURLEncoding.EncodeToString(secret)
	}
	return ports.SignInSecrets{State: random(), Nonce: random(), Verifier: random()}
}

// NewToken returns a random token for a link or cookie, and the hash to store. The token starts with
// the tenant ID, so the core knows where to look for the hash.
func NewToken(tenantID uuid.UUID) (token string, hash []byte) {
	secret := make([]byte, secretBytes)
	rand.Read(secret) // Never fails: Go stops the program instead.
	return tenantID.String() + "." + base64.RawURLEncoding.EncodeToString(secret), hashSecret(secret)
}

// ReadToken splits a token that a caller sent. Naming another tenant gains nothing, because the hash
// is only looked up inside the tenant that is named.
func ReadToken(token string) (tenantID uuid.UUID, hash []byte, ok bool) {
	id, encoded, found := strings.Cut(token, ".")
	if !found || len(token) > 100 {
		return uuid.Nil(), nil, false
	}
	tenantID, err := uuid.Parse(id)
	if err != nil || tenantID == uuid.Nil() {
		return uuid.Nil(), nil, false
	}
	secret, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || len(secret) != secretBytes {
		return uuid.Nil(), nil, false
	}
	return tenantID, hashSecret(secret), true
}

// A plain hash is enough, because nobody can guess 32 random bytes.
func hashSecret(secret []byte) []byte {
	sum := sha256.Sum256(secret)
	return sum[:]
}
