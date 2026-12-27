package domain

import (
	"bytes"
	"strings"
	"testing"
)

func TestCheckRoles(t *testing.T) {
	one, same, two := "d1", "d1", "d2"
	for _, roles := range [][]Role{
		nil, {{Name: "staff"}, {Name: Builder}, {Name: ProcessOwner}, {Name: TenantAdmin}},
		{{Manager, &one}, {Manager, &two}, {Name: Manager}},
	} {
		if err := CheckRoles(roles); err != nil {
			t.Errorf("%v: %v", roles, err)
		}
	}
	for _, roles := range [][]Role{
		{{Name: "external"}}, {{Name: "operator"}}, {{Name: ""}}, {{TenantAdmin, &one}},
		{{Name: Builder}, {Name: Builder}}, {{Manager, &one}, {Manager, &same}},
	} {
		if CheckRoles(roles) == nil {
			t.Errorf("%v was accepted", roles)
		}
	}
	left := Without([]Role{{Manager, &one}, {Manager, &two}, {Name: Manager}}, []Role{{Manager, &same}, {Name: Manager}})
	if len(left) != 1 || left[0].DepartmentID != &two {
		t.Errorf("left = %v", left)
	}
}

// A request may hold a password, so its hash must not be guessable without the key.
func TestFingerprintNeedsTheKey(t *testing.T) {
	first, err := NewSecretBox(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewSecretBox(strings.Repeat("cd", 32))
	if err != nil {
		t.Fatal(err)
	}
	print := first.Fingerprint([]byte("request"))
	if len(print) != 32 || !bytes.Equal(print, first.Fingerprint([]byte("request"))) {
		t.Error("the fingerprint changes")
	}
	if bytes.Equal(print, second.Fingerprint([]byte("request"))) || bytes.Equal(print, first.Fingerprint([]byte("other"))) {
		t.Error("the fingerprint does not depend on the key and the request")
	}
}
