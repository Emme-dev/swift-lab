// Package portstest has stand-ins for what is outside the core.
package portstest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// ErrDown is what a stand-in answers when it is switched off.
var ErrDown = errors.New("switched off")

type upload struct {
	key   string
	parts map[int][]byte
}

// Files keeps files in memory.
type Files struct {
	mutex   sync.Mutex
	files   map[string][]byte
	uploads map[string]upload
	started int
	// Down makes every call fail.
	Down bool
}

// NewFiles returns an empty store.
func NewFiles() *Files { return &Files{files: map[string][]byte{}, uploads: map[string]upload{}} }

// Count returns the number of files and of unfinished uploads.
func (f *Files) Count() (files, uploads int) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return len(f.files), len(f.uploads)
}

// Send puts a part in storage, as a browser with a link does.
func (f *Files) Send(link string, content []byte) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	var id string
	var number, size int
	if _, err := fmt.Sscanf(link, "memory://%s %d %d", &id, &number, &size); err != nil {
		return err
	}
	upload, ok := f.uploads[id]
	if !ok {
		return ports.ErrNoFile
	}
	if len(content) != size {
		return errors.New("another size than the link allows")
	}
	upload.parts[number] = content
	return nil
}

func (f *Files) lock() (func(), error) {
	f.mutex.Lock()
	if f.Down {
		f.mutex.Unlock()
		return nil, ErrDown
	}
	return f.mutex.Unlock, nil
}

// Bucket has the name of the area.
func (f *Files) Bucket(area ports.FileArea) (string, error) { return string(area), nil }

// StartUpload opens an upload.
func (f *Files) StartUpload(_ context.Context, place ports.FilePlace, _ string) (string, error) {
	unlock, err := f.lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	f.started++
	id := fmt.Sprintf("upload-%d", f.started)
	f.uploads[id] = upload{place.Key(), map[int][]byte{}}
	return id, nil
}

// PartLink returns a link for Send.
func (f *Files) PartLink(_ context.Context, _ ports.FilePlace, uploadID string, number int, size int64, _ time.Duration) (string, error) {
	unlock, err := f.lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	return fmt.Sprintf("memory://%s %d %d", uploadID, number, size), nil
}

// UploadedParts lists what has arrived.
func (f *Files) UploadedParts(_ context.Context, place ports.FilePlace, uploadID string) ([]ports.FilePart, error) {
	unlock, err := f.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	upload, ok := f.uploads[uploadID]
	if !ok || upload.key != place.Key() {
		return nil, ports.ErrNoFile
	}
	var parts []ports.FilePart
	for number, content := range upload.parts {
		parts = append(parts, ports.FilePart{Number: number, Size: int64(len(content)), Tag: "tag"})
	}
	slices.SortFunc(parts, func(a, b ports.FilePart) int { return a.Number - b.Number })
	return parts, nil
}

// FinishUpload joins the parts.
func (f *Files) FinishUpload(_ context.Context, place ports.FilePlace, uploadID string, parts []ports.FilePart) error {
	unlock, err := f.lock()
	if err != nil {
		return err
	}
	defer unlock()
	upload, ok := f.uploads[uploadID]
	if !ok {
		return ports.ErrNoFile
	}
	var content []byte
	for _, part := range parts {
		content = append(content, upload.parts[part.Number]...)
	}
	f.files[place.Key()] = content
	delete(f.uploads, uploadID)
	return nil
}

// CancelUpload forgets the parts.
func (f *Files) CancelUpload(_ context.Context, _ ports.FilePlace, uploadID string) error {
	unlock, err := f.lock()
	if err != nil {
		return err
	}
	defer unlock()
	delete(f.uploads, uploadID)
	return nil
}

// Save keeps a file.
func (f *Files) Save(_ context.Context, place ports.FilePlace, _ string, content []byte) error {
	unlock, err := f.lock()
	if err != nil {
		return err
	}
	defer unlock()
	f.files[place.Key()] = content
	return nil
}

// Open reads a file.
func (f *Files) Open(_ context.Context, place ports.FilePlace) (io.ReadCloser, error) {
	unlock, err := f.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	content, ok := f.files[place.Key()]
	if !ok {
		return nil, ports.ErrNoFile
	}
	return io.NopCloser(bytes.NewReader(content)), nil
}

// Delete removes a file.
func (f *Files) Delete(_ context.Context, place ports.FilePlace) error {
	unlock, err := f.lock()
	if err != nil {
		return err
	}
	defer unlock()
	delete(f.files, place.Key())
	return nil
}

// Scanner calls everything that contains "VIRUS" infected.
type Scanner struct {
	mutex sync.Mutex
	// Failures is how many scans fail before one works.
	Failures int
}

// IsInfected scans.
func (s *Scanner) IsInfected(_ context.Context, content io.Reader) (bool, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.Failures > 0 {
		s.Failures--
		return false, ErrDown
	}
	all, err := io.ReadAll(content)
	return bytes.Contains(all, []byte("VIRUS")), err
}
