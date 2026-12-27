package domain

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxEmail = 254
	maxName  = 200
)

// Rules that an invited person's details can break.
var (
	ErrInvalidEmail = errors.New("not a valid email address")
	ErrInvalidName  = errors.New("a name needs 1 to 200 characters on one line")
)

// NormalizeEmail returns the address in the form in which it is stored and compared.
func NormalizeEmail(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > maxEmail {
		return "", ErrInvalidEmail
	}
	return value, nil
}

// NormalizeName trims a name that people will see.
func NormalizeName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > maxName || strings.ContainsFunc(value, unicode.IsControl) {
		return "", ErrInvalidName
	}
	return value, nil
}
