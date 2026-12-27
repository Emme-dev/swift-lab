package handlers

import (
	"encoding/base64"
	"testing"

	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
)

func TestADamagedCookieStartsNothing(t *testing.T) {
	encode := func(text string) string { return base64.RawURLEncoding.EncodeToString([]byte(text)) }
	if got := readStarted(encode(`{"Provider":"google","ReturnPath":"/app"}`)); got.Provider != "google" || got.ReturnPath != "/app" {
		t.Errorf("started = %+v", got)
	}
	for _, value := range []string{"", "%", encode("{"), encode(`{"Provider":"google"}`), encode(`{"Provider":"google","ReturnPath":"//evil.example"}`)} {
		if got := readStarted(value); got != (startedSignIn{}) {
			t.Errorf("%q gave %+v", value, got)
		}
	}
	if services.IsSameSignIn(services.ProviderSignIn{}, "") {
		t.Error("two missing states are the same sign-in")
	}
}

func TestOwnPath(t *testing.T) {
	for _, path := range []string{"/", "/a", "/studio/processes?status=draft#top", "/~x"} {
		if !ownPath.MatchString(path) {
			t.Errorf("%q was refused", path)
		}
	}
	for _, path := range []string{"", "a", "//evil.example", "/\\evil.example", "/a\\b", "https://evil.example", "/a b", "/a\nb", "/\t/evil.example", "/é"} {
		if ownPath.MatchString(path) {
			t.Errorf("%q was accepted", path)
		}
	}
}
