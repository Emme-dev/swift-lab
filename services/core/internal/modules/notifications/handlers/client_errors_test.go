package handlers

import (
	"strings"
	"testing"
)

func TestCleanRemovesWhatMayBePrivate(t *testing.T) {
	token := strings.Repeat("aB3_", 11)
	for text, want := range map[string]string{
		"TypeError: x is undefined":                            "TypeError: x is undefined",
		"failed https://a.example/b?email=x@y.example&z=1 now": "failed https://a.example/b now",
		"/invitation#" + token:                                 "/invitation",
		"/auth/invitations/" + token + "/accept":               "/auth/invitations/[removed]/accept",
		"unknown person@example.test":                          "unknown [removed]",
		"/processes/0198a000-0000-7000-8000-000000000001":      "/processes/0198a000-0000-7000-8000-000000000001",
	} {
		if got := clean(text); got != want {
			t.Errorf("%q became %q", text, got)
		}
	}
}
