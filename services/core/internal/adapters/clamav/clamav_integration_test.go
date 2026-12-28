//go:build integration

package clamav

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func scan(t *testing.T, content io.Reader) bool {
	t.Helper()
	scanner, err := New(os.Getenv("CLAMAV_ADDR"))
	if err != nil {
		t.Fatal(err)
	}
	infected, err := scanner.IsInfected(t.Context(), content)
	if err != nil {
		t.Fatal(err)
	}
	return infected
}

func zipped(t *testing.T, write func(io.Writer) error) io.Reader {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	entry, err := writer.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if err := write(entry); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &archive
}

func TestRealScans(t *testing.T) {
	// The harmless standard test file. It is in two halves here, or virus scanners would remove
	// this source file.
	virus := `X5O!P%@AP[4\PZX54(P^)7CC)7}$` + `EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`
	if !scan(t, strings.NewReader(virus)) {
		t.Error("the test virus was not found")
	}
	if !scan(t, zipped(t, func(w io.Writer) error { _, err := io.WriteString(w, virus); return err })) {
		t.Error("the test virus was not found inside a Word file")
	}
	if scan(t, bytes.NewReader(bytes.Repeat([]byte("SYNTHETIC "), 25<<20/10))) {
		t.Error("a clean file of 25 MB was refused")
	}
	// Over the limit of 200 MB in deploy/docker-compose.yml. By default, ClamAV scans only the
	// start of this file and calls it clean.
	if !scan(t, zipped(t, func(w io.Writer) error {
		block := make([]byte, 1<<20)
		for range 210 {
			if _, err := w.Write(block); err != nil {
				return err
			}
		}
		return nil
	})) {
		t.Error("a file that is too large inside was called clean")
	}
}
