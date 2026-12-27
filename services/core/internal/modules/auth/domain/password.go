package domain

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// ErrInvalidPassword means that a new password is too short or too long.
var ErrInvalidPassword = errors.New("a password needs 12 to 200 characters")

// Argon2id settings: the second recommended option of RFC 9106. A stored hash names its own
// settings, so these can be raised later.
const (
	argonTime    = 3
	argonMemory  = 64 * 1024 // KiB
	argonThreads = 4
	argonSalt    = 16
	argonKey     = 32
	maxMemory    = 1024 * 1024
)

// CheckNewPassword applies the length rule.
func CheckNewPassword(password string) error {
	if length := utf8.RuneCountInString(password); !utf8.ValidString(password) || length < 12 || length > 200 {
		return ErrInvalidPassword
	}
	return nil
}

// HashPassword returns the text to store.
func HashPassword(password string) string {
	salt := make([]byte, argonSalt)
	rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKey)
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads, encode(salt), encode(key))
}

// unknownPassword is compared when there is no account, so that the answer takes as long.
var unknownPassword = HashPassword(base64.RawStdEncoding.EncodeToString(randomBytes(32)))

func randomBytes(count int) []byte {
	value := make([]byte, count)
	rand.Read(value)
	return value
}

// PasswordMatches compares in constant time. A nil hash does the same work and never matches.
func PasswordMatches(stored *string, password string) (bool, error) {
	encoded := unknownPassword
	if stored != nil {
		encoded = *stored
	}
	parts := strings.Split(encoded, "$")
	var version int
	var memory, passes uint32
	var threads uint8
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errors.New("stored password hash has an unknown form")
	}
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errors.New("stored password hash has an unknown version")
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil || passes == 0 || threads == 0 || memory > maxMemory {
		return false, errors.New("stored password hash has unusable settings")
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	key, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || keyErr != nil || len(key) < 16 {
		return false, errors.New("stored password hash cannot be read")
	}
	given := argon2.IDKey([]byte(password), salt, passes, memory, threads, uint32(len(key)))
	return subtle.ConstantTimeCompare(given, key) == 1 && stored != nil, nil
}
