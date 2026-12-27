// Package domain holds the rules for accounts and sign-in.
package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"
	"uuid"
)

// InvitationLifetime is how long an invitation can be accepted.
const InvitationLifetime = 7 * 24 * time.Hour

const secretBytes = 32

// NewToken returns a random token for a link, and the hash to store. The token starts with the
// tenant ID, so the core knows where to look for the hash.
func NewToken(tenantID uuid.UUID) (token string, hash []byte) {
	secret := make([]byte, secretBytes)
	rand.Read(secret) // Never fails: Go stops the program instead.
	return tenantID.String() + "." + base64.RawURLEncoding.EncodeToString(secret), hashSecret(secret)
}

// A plain hash is enough, because nobody can guess 32 random bytes.
func hashSecret(secret []byte) []byte {
	sum := sha256.Sum256(secret)
	return sum[:]
}
