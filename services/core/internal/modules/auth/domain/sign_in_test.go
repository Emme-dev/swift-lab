package domain

import (
	"bytes"
	"encoding/hex"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"
)

func TestReadToken(t *testing.T) {
	tenant := uuid.New()
	token, hash := NewToken(tenant)
	if gotTenant, gotHash, ok := ReadToken(token); !ok || gotTenant != tenant || !bytes.Equal(gotHash, hash) {
		t.Error("a new token cannot be read")
	}
	id, secret, _ := strings.Cut(token, ".")
	for _, wrong := range []string{"", ".", id, id + ".", secret, "x." + secret, uuid.Nil().String() + "." + secret, id + "." + secret[1:], token + "A", id + "." + secret + "=", token + strings.Repeat("A", 1000)} {
		if _, _, ok := ReadToken(wrong); ok {
			t.Errorf("%q was read", wrong)
		}
	}
}

func TestPasswords(t *testing.T) {
	first, second := HashPassword("synthetic password"), HashPassword("synthetic password")
	if first == second {
		t.Error("two hashes of one password are equal")
	}
	if !strings.HasPrefix(first, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Errorf("settings = %s", first)
	}
	for password, want := range map[string]bool{"synthetic password": true, "Synthetic password": false, "": false} {
		if got, err := PasswordMatches(&first, password); got != want || err != nil {
			t.Errorf("%q matches = %t, %v", password, got, err)
		}
	}
	if got, err := PasswordMatches(nil, "synthetic password"); got || err != nil {
		t.Errorf("no account matches = %t, %v", got, err)
	}
	for _, broken := range []string{"", "$2a$10$x", "$argon2id$v=19$m=65536,t=0,p=4$AAAA$AAAA", "$argon2id$v=19$m=4294967295,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAA", "$argon2id$v=19$m=64,t=1,p=1$AAAA$"} {
		if got, err := PasswordMatches(&broken, ""); got || err == nil {
			t.Errorf("the hash %q was used", broken)
		}
	}
	for password, ok := range map[string]bool{strings.Repeat("a", 11): false, strings.Repeat("é", 12): true, strings.Repeat("a", 200): true, strings.Repeat("a", 201): false, "aaaaaaaaaaaa\xff": false} {
		if err := CheckNewPassword(password); (err == nil) != ok {
			t.Errorf("a password of %d bytes: %v", len(password), err)
		}
	}
}

// The test values of RFC 6238, appendix B, cut to six digits.
func TestCodesFollowTheStandard(t *testing.T) {
	secret := []byte("12345678901234567890")
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"} {
		if got := codeAt(secret, at/codePeriod); got != want {
			t.Errorf("code at %d = %s, want %s", at, got, want)
		}
		if step, ok := MatchCode(secret, want, time.Unix(at, 0), nil); !ok || step != at/codePeriod {
			t.Errorf("code at %d was refused", at)
		}
	}
}

func TestACodeWorksOnceAndNearItsTime(t *testing.T) {
	secret, now := NewTwoFactorSecret(), time.Unix(1_800_000_000, 0)
	step := now.Unix() / codePeriod
	for offset, want := range map[int64]bool{-2: false, -1: true, 0: true, 1: true, 2: false} {
		if _, ok := MatchCode(secret, codeAt(secret, step+offset), now, nil); ok != want {
			t.Errorf("a code %d steps away: accepted = %t", offset, ok)
		}
	}
	if _, ok := MatchCode(secret, codeAt(secret, step), now, &step); ok {
		t.Error("the same code was accepted again")
	}
	if _, ok := MatchCode(secret, "", now, nil); ok {
		t.Error("no code was accepted")
	}
}

func TestShowSecret(t *testing.T) {
	text, uri := ShowSecret([]byte("12345678901234567890"), "a+b@example.test")
	parsed, err := url.Parse(uri)
	if err != nil {
		t.Fatal(err)
	}
	if text != "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ" || parsed.Scheme != "otpauth" || parsed.Host != "totp" ||
		parsed.Path != "/Swift Lab:a+b@example.test" || parsed.Query().Get("secret") != text || strings.Contains(uri, "Swift+Lab") {
		t.Errorf("address = %s", uri)
	}
}

func TestRecoveryCodes(t *testing.T) {
	codes, hashes := NewRecoveryCodes()
	if len(codes) != 10 || len(hashes) != 10 {
		t.Fatalf("%d codes and %d hashes", len(codes), len(hashes))
	}
	for i, code := range codes {
		if len(code) != 19 || slices.Index(codes, code) != i {
			t.Errorf("code %q is short or repeated", code)
		}
		for _, typed := range []string{code, strings.ToLower(code), strings.ReplaceAll(code, "-", ""), " " + strings.ReplaceAll(code, "-", " ")} {
			if !bytes.Equal(HashRecoveryCode(typed), hashes[i]) {
				t.Errorf("%q was not recognised", typed)
			}
		}
	}
}

func TestSecretsOpenOnlyForTheirUser(t *testing.T) {
	box, err := NewSecretBox(hex.EncodeToString(randomBytes(32)))
	if err != nil {
		t.Fatal(err)
	}
	tenant, user, secret := uuid.New(), uuid.New(), NewTwoFactorSecret()
	sealed := box.Seal(secret, tenant, user)
	if bytes.Contains(sealed, secret) {
		t.Error("the secret is readable")
	}
	if got, err := box.Open(sealed, tenant, user); err != nil || !bytes.Equal(got, secret) {
		t.Errorf("open: %v", err)
	}
	if _, err := box.Open(sealed, tenant, uuid.New()); err == nil {
		t.Error("the secret opened for another user")
	}
	if _, err := box.Open(sealed, uuid.New(), user); err == nil {
		t.Error("the secret opened for another tenant")
	}
	for _, key := range []string{"", "abcd", strings.Repeat("z", 64), strings.Repeat("a", 66)} {
		if _, err := NewSecretBox(key); err == nil {
			t.Errorf("the key %q was accepted", key)
		}
	}
}

func TestTheTenthFailureLocksFor15Minutes(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	var failures int16
	var until *time.Time
	for i := range 10 {
		var locked bool
		failures, until, locked = AddFailure(failures, until, now)
		if locked != (i == 9) || IsLocked(until, now) != (i == 9) {
			t.Fatalf("after %d failures: locked = %t", i+1, locked)
		}
	}
	later := now.Add(15 * time.Minute)
	if !IsLocked(until, later.Add(-time.Second)) || IsLocked(until, later) {
		t.Error("the lock does not last 15 minutes")
	}
	if failures, until, locked := AddFailure(failures, until, later); failures != 1 || until != nil || locked {
		t.Error("counting did not start again")
	}
}

func TestAreas(t *testing.T) {
	for _, test := range []struct {
		kind         string
		roles        []string
		hasTwoFactor bool
		want         string
	}{
		{Staff, []string{"staff"}, false, "workspace"},
		{Staff, []string{"manager"}, true, "workspace"},
		{Staff, []string{Builder}, false, "workspace studio"},
		{Staff, []string{ProcessOwner, TenantAdmin}, true, "workspace studio admin"},
		{Staff, []string{TenantAdmin}, false, "workspace"},
		{External, []string{TenantAdmin}, true, "portal"},
	} {
		if got := strings.Join(Areas(test.kind, test.roles, test.hasTwoFactor), " "); got != test.want {
			t.Errorf("%v: areas = %q, want %q", test, got, test.want)
		}
	}
}
