package domain

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // RFC 6238 and every authenticator app use HMAC-SHA-1.
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"uuid"
)

const (
	codePeriod = 30 // seconds
	codeDigits = 6
	issuer     = "Swift Lab"

	recoveryCodes     = 10
	recoveryCodeBytes = 10 // 80 random bits, or 16 letters and digits
)

var letters = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewTwoFactorSecret returns the secret that the core and an authenticator app share.
func NewTwoFactorSecret() []byte { return randomBytes(20) }

// ShowSecret returns the secret as text to type, and as the address for a QR code.
func ShowSecret(secret []byte, email string) (text, uri string) {
	text = letters.EncodeToString(secret)
	query := url.Values{"secret": {text}, "issuer": {issuer}}
	label := url.PathEscape(issuer) + ":" + url.PathEscape(email)
	return text, "otpauth://totp/" + label + "?" + strings.ReplaceAll(query.Encode(), "+", "%20")
}

// MatchCode returns the time step of a correct code (RFC 6238). It accepts one step of clock
// difference, and no step that is not newer than the last accepted one.
func MatchCode(secret []byte, code string, now time.Time, lastStep *int64) (step int64, ok bool) {
	current := now.Unix() / codePeriod
	for candidate := current - 1; candidate <= current+1; candidate++ {
		matches := subtle.ConstantTimeCompare([]byte(codeAt(secret, candidate)), []byte(code)) == 1
		if matches && (lastStep == nil || candidate > *lastStep) {
			step, ok = candidate, true
		}
	}
	return step, ok
}

func codeAt(secret []byte, step int64) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	mac := hmac.New(sha1.New, secret)
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:]) & 0x7fffffff
	return fmt.Sprintf("%0*d", codeDigits, value%1_000_000)
}

// NewRecoveryCodes returns ten codes to show once, and their hashes.
func NewRecoveryCodes() (codes []string, hashes [][]byte) {
	for range recoveryCodes {
		text := letters.EncodeToString(randomBytes(recoveryCodeBytes))
		codes = append(codes, text[:4]+"-"+text[4:8]+"-"+text[8:12]+"-"+text[12:])
		hashes = append(hashes, hashSecret([]byte(text)))
	}
	return codes, hashes
}

// HashRecoveryCode accepts a code with or without dashes and spaces, in any case.
func HashRecoveryCode(code string) []byte {
	code = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
	return hashSecret([]byte(code))
}

// SecretBox encrypts two-factor secrets with AES-256-GCM.
type SecretBox struct {
	aead           cipher.AEAD
	fingerprintKey []byte
}

// NewSecretBox reads a key of 64 hexadecimal characters.
func NewSecretBox(key string) (*SecretBox, error) {
	raw, err := hex.DecodeString(key)
	if err != nil || len(raw) != 32 {
		return nil, errors.New("the encryption key must be 64 hexadecimal characters")
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, fmt.Errorf("prepare encryption: %w", err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, fmt.Errorf("prepare encryption: %w", err)
	}
	// A key of its own, so that the same key never does two jobs.
	fingerprintKey, err := hkdf.Key(sha256.New, raw, nil, "swift-lab request fingerprint", 32)
	if err != nil {
		return nil, fmt.Errorf("prepare encryption: %w", err)
	}
	return &SecretBox{aead, fingerprintKey}, nil
}

// Fingerprint recognises the same data again. It needs a key, because data such as a password could
// be guessed from a plain hash.
func (b *SecretBox) Fingerprint(data []byte) []byte {
	mac := hmac.New(sha256.New, b.fingerprintKey)
	mac.Write(data)
	return mac.Sum(nil)
}

// Seal binds the secret to its user, so it cannot be copied to another account.
func (b *SecretBox) Seal(secret []byte, tenantID, userID uuid.UUID) []byte {
	return b.aead.Seal(nil, nil, secret, owner(tenantID, userID))
}

// Open returns the secret of this user.
func (b *SecretBox) Open(sealed []byte, tenantID, userID uuid.UUID) ([]byte, error) {
	secret, err := b.aead.Open(nil, nil, sealed, owner(tenantID, userID))
	if err != nil {
		return nil, errors.New("the two-factor secret cannot be decrypted")
	}
	return secret, nil
}

func owner(tenantID, userID uuid.UUID) []byte {
	return []byte(tenantID.String() + "/" + userID.String())
}
