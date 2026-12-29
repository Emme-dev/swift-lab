// Package domain holds the rules for SOP documents.
package domain

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kinds of document.
const (
	PDF  = "application/pdf"
	Word = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	Text = "text/plain"
)

// Limits from docs/API.md section 6.
const (
	LargestFile = 25 << 20
	LongestText = 500_000
	PartSize    = 5 << 20
	// A Word file is an archive. More entries than this is an attack, not a document.
	mostEntries = 10_000
)

// Statuses of a document. Only a clean one can start a job.
const (
	Pending  = "pending"
	Clean    = "clean"
	Infected = "infected"
	Rejected = "rejected"
)

// Rules that a document can break.
var (
	ErrInvalidName = errors.New("a document name needs 1 to 200 characters on one line")
	ErrEmpty       = errors.New("the document has no content")
	ErrTooLarge    = errors.New("the document is too large")
	ErrWrongType   = errors.New("the document is not of an accepted type")
	ErrChanged     = errors.New("the content is not what was announced")
)

// NormalizeName trims a name.
func NormalizeName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if length := utf8.RuneCountInString(value); length < 1 || length > 200 || strings.ContainsFunc(value, unicode.IsControl) {
		return "", ErrInvalidName
	}
	return value, nil
}

// CheckAnnounced decides whether an upload may start.
func CheckAnnounced(contentType string, size int64) error {
	switch {
	case contentType != PDF && contentType != Word:
		return ErrWrongType
	case size < 1:
		return ErrEmpty
	case size > LargestFile:
		return ErrTooLarge
	}
	return nil
}

// CheckText decides whether pasted text can be a document.
func CheckText(text string) error {
	switch {
	case strings.TrimSpace(text) == "", strings.ContainsRune(text, 0):
		return ErrEmpty
	case utf8.RuneCountInString(text) > LongestText:
		return ErrTooLarge
	}
	return nil
}

// Parts returns the size of each part of a file.
func Parts(size int64) []int64 {
	var parts []int64
	for ; size > PartSize; size -= PartSize {
		parts = append(parts, PartSize)
	}
	return append(parts, size)
}

// CheckContent compares a file with what was announced. The type comes from the content, never from
// the name.
func CheckContent(contentType string, size int64, hash, content []byte) error {
	if sum := sha256.Sum256(content); int64(len(content)) != size || !bytes.Equal(sum[:], hash) {
		return ErrChanged
	}
	switch contentType {
	case Text:
		return nil
	case PDF:
		if bytes.HasPrefix(content, []byte("%PDF-")) {
			return nil
		}
	case Word:
		if isWord(content) {
			return nil
		}
	}
	return ErrWrongType
}

// An archive may follow other content, such as a program, so the start is checked as well.
func isWord(content []byte) bool {
	if !bytes.HasPrefix(content, []byte("PK\x03\x04")) {
		return false
	}
	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil || len(archive.File) > mostEntries {
		return false
	}
	has := func(name string) bool {
		return slices.ContainsFunc(archive.File, func(file *zip.File) bool { return strings.EqualFold(file.Name, name) })
	}
	return has("[Content_Types].xml") && has("word/document.xml") && !has("word/vbaProject.bin")
}
