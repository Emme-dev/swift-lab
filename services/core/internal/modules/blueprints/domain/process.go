// Package domain holds the rules for processes.
package domain

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
)

// Rules that a process can break.
var (
	ErrInvalidName   = errors.New("a process name needs 1 to 200 characters on one line")
	ErrInvalidPrefix = errors.New("a record prefix needs 2 to 6 capital letters")
)

var prefix = regexp.MustCompile(`^[A-Z]{2,6}$`)

// CheckPrefix applies the rule for record references such as ORD-000123.
func CheckPrefix(value string) error {
	if !prefix.MatchString(value) {
		return ErrInvalidPrefix
	}
	return nil
}

// NormalizeName trims a name.
func NormalizeName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if length := utf8.RuneCountInString(value); length < 1 || length > 200 || strings.ContainsFunc(value, unicode.IsControl) {
		return "", ErrInvalidName
	}
	return value, nil
}

// Sight says which processes a person may see (API-23).
type Sight struct {
	All bool
	// Own means the processes that the person owns.
	Own bool
	// Departments whose processes the person may see.
	Departments []string
}

// SightOf combines what each role allows. Admins need two-factor sign-in.
func SightOf(roles []auth.Role, isAdmin bool) Sight {
	sight := Sight{All: isAdmin}
	for _, role := range roles {
		switch {
		case role.Name == auth.Builder, role.Name == auth.Manager && role.DepartmentID == nil:
			sight.All = true
		case role.Name == auth.Manager:
			sight.Departments = append(sight.Departments, *role.DepartmentID)
		case role.Name == auth.ProcessOwner:
			sight.Own = true
		}
	}
	return sight
}

// Sees reports whether one process is visible.
func (s Sight) Sees(isOwn bool, departmentID string) bool {
	return s.All || s.Own && isOwn || slices.Contains(s.Departments, departmentID)
}

// Actions on a process.
const (
	Rename      = "rename"
	ChangeOwner = "change_owner"
)

// Actions returns what a person may do with a process. An admin may only hand it to a new owner, so
// that it is not lost when its owner leaves.
func Actions(isOwner, isAdmin bool) []string {
	switch {
	case isOwner:
		return []string{Rename, ChangeOwner}
	case isAdmin:
		return []string{ChangeOwner}
	default:
		return []string{}
	}
}
