package domain

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"testing"
)

func archive(t *testing.T, names ...string) []byte {
	t.Helper()
	var content bytes.Buffer
	writer := zip.NewWriter(&content)
	for _, name := range names {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte("SYNTHETIC")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return content.Bytes()
}

func TestTheRealTypeCounts(t *testing.T) {
	word := archive(t, "[Content_Types].xml", "word/document.xml")
	many := []string{"[Content_Types].xml", "word/document.xml"}
	for range mostEntries {
		many = append(many, "word/x.xml")
	}
	for name, test := range map[string]struct {
		kind    string
		content []byte
		want    error
	}{
		"PDF":                       {PDF, []byte("%PDF-1.7 SYNTHETIC"), nil},
		"Word":                      {Word, word, nil},
		"text":                      {Text, []byte("SYNTHETIC"), nil},
		"program called PDF":        {PDF, []byte("MZ\x90\x00 program"), ErrWrongType},
		"program that mentions PDF": {PDF, []byte("MZ\x90\x00 %PDF-1.7"), ErrWrongType},
		"program called Word":       {Word, []byte("MZ\x90\x00 program"), ErrWrongType},
		"program with Word inside":  {Word, append([]byte("MZ\x90\x00"), word...), ErrWrongType},
		"Word called PDF":           {PDF, word, ErrWrongType},
		"PDF called Word":           {Word, []byte("%PDF-1.7"), ErrWrongType},
		"another archive":           {Word, archive(t, "readme.txt"), ErrWrongType},
		"Excel":                     {Word, archive(t, "[Content_Types].xml", "xl/workbook.xml"), ErrWrongType},
		"Word with macros":          {Word, archive(t, "[Content_Types].xml", "word/document.xml", "word/vbaProject.bin"), ErrWrongType},
		"broken archive":            {Word, word[:len(word)/2], ErrWrongType},
		"archive with many entries": {Word, archive(t, many...), ErrWrongType},
		"unknown type":              {"image/png", []byte("%PDF-1.7"), ErrWrongType},
	} {
		hash := sha256.Sum256(test.content)
		if err := CheckContent(test.kind, int64(len(test.content)), hash[:], test.content); !errors.Is(err, test.want) {
			t.Errorf("%s: %v, want %v", name, err, test.want)
		}
	}
}

func TestChangedContentIsNoticed(t *testing.T) {
	content := []byte("%PDF-1.7 SYNTHETIC")
	hash := sha256.Sum256(content)
	for name, err := range map[string]error{
		"other content": CheckContent(PDF, int64(len(content)), hash[:], bytes.ToUpper(append([]byte("%PDF-1.7 "), "synthetiC"...))[:len(content)-1]),
		"other size":    CheckContent(PDF, int64(len(content))+1, hash[:], content),
		"other hash":    CheckContent(PDF, int64(len(content)), make([]byte, 32), content),
	} {
		if !errors.Is(err, ErrChanged) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLimitsBeforeAnUpload(t *testing.T) {
	for _, test := range []struct {
		kind string
		size int64
		want error
	}{
		{PDF, 1, nil}, {Word, LargestFile, nil}, {PDF, 0, ErrEmpty}, {PDF, -1, ErrEmpty}, {PDF, LargestFile + 1, ErrTooLarge},
		{Text, 1, ErrWrongType}, {"application/x-msdownload", 1, ErrWrongType},
	} {
		if err := CheckAnnounced(test.kind, test.size); !errors.Is(err, test.want) {
			t.Errorf("%s of %d bytes: %v", test.kind, test.size, err)
		}
	}
	for text, want := range map[string]error{
		"SYNTHETIC\nSOP": nil, strings.Repeat("é", LongestText): nil, " \n": ErrEmpty, "a\x00b": ErrEmpty, strings.Repeat("é", LongestText+1): ErrTooLarge,
	} {
		if err := CheckText(text); !errors.Is(err, want) {
			t.Errorf("text of %d bytes: %v, want %v", len(text), err, want)
		}
	}
	for name, want := range map[string]error{" SOP.pdf ": nil, " ": ErrInvalidName, "a\nb": ErrInvalidName, strings.Repeat("x", 201): ErrInvalidName} {
		if _, err := NormalizeName(name); !errors.Is(err, want) {
			t.Errorf("%q: %v", name, err)
		}
	}
	for size, want := range map[int64][]int64{1: {1}, PartSize: {PartSize}, PartSize + 1: {PartSize, 1}, 2 * PartSize: {PartSize, PartSize}} {
		if got := Parts(size); !slices.Equal(got, want) {
			t.Errorf("parts of %d: %v", size, got)
		}
	}
}
