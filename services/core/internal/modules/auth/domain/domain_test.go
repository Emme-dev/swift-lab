package domain

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
	"uuid"
)

func TestTokensAreRandomAndOnlyTheirHashIsKept(t *testing.T) {
	tenant := uuid.New()
	first, hash := NewToken(tenant)
	second, _ := NewToken(tenant)
	if first == second {
		t.Fatal("two tokens are equal")
	}
	id, secret, _ := strings.Cut(first, ".")
	raw, err := base64.RawURLEncoding.DecodeString(secret)
	if err != nil || len(raw) != 32 || id != tenant.String() {
		t.Fatalf("token has an unexpected form: %v", err)
	}
	if want := sha256.Sum256(raw); !bytes.Equal(hash, want[:]) {
		t.Error("the hash does not belong to the token")
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got, err := NormalizeEmail("  Ade.Bello@Example.TEST "); got != "ade.bello@example.test" || err != nil {
		t.Errorf("email = %q, %v", got, err)
	}
	for _, value := range []string{"", "ade", "ade@", "Ade <ade@example.test>", "a@example.test\nBcc: b@example.test", strings.Repeat("a", 250) + "@example.test"} {
		if _, err := NormalizeEmail(value); err == nil {
			t.Errorf("%q was accepted", value)
		}
	}
}

func TestNormalizeName(t *testing.T) {
	if got, err := NormalizeName(" Adé Bello "); got != "Adé Bello" || err != nil {
		t.Errorf("name = %q, %v", got, err)
	}
	for _, value := range []string{"", "  ", "Ade\nBello", "\xff", strings.Repeat("a", 201)} {
		if _, err := NormalizeName(value); err == nil {
			t.Errorf("%q was accepted", value)
		}
	}
}
