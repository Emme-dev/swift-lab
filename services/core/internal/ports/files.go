package ports

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrNoFile means that storage has no such file or upload.
var ErrNoFile = errors.New("the file is not in storage")

// FileArea is a kind of file. Each has its own bucket and its own rights.
type FileArea string

// SOPUploads holds original SOP files. Intelligence can read them, so nothing about payments may
// ever go here.
const SOPUploads FileArea = "sops"

// FilePlace says where one file is. It always names the tenant, and never a person or a file name.
type FilePlace struct {
	Area             FileArea
	TenantID, FileID string
}

// Key is where the file sits in the bucket of its area.
func (p FilePlace) Key() string { return p.TenantID + "/" + string(p.Area) + "/" + p.FileID }

// FilePart is a part of an unfinished upload that has arrived.
type FilePart struct {
	Number int
	Size   int64
	// Tag is what storage calls the content of this part.
	Tag string
}

// FileStore keeps files outside the database.
type FileStore interface {
	// Bucket names the bucket of an area, for messages to a service that may read it.
	Bucket(area FileArea) (string, error)
	// StartUpload returns the ID of an upload that arrives in parts.
	StartUpload(ctx context.Context, place FilePlace, contentType string) (string, error)
	// PartLink lets a browser send one part of exactly this size, without any other right.
	PartLink(ctx context.Context, place FilePlace, uploadID string, number int, size int64, lifetime time.Duration) (string, error)
	// UploadedParts lists the parts that have arrived, in order.
	UploadedParts(ctx context.Context, place FilePlace, uploadID string) ([]FilePart, error)
	// FinishUpload joins the parts. After it, the links no longer work.
	FinishUpload(ctx context.Context, place FilePlace, uploadID string, parts []FilePart) error
	// CancelUpload deletes the parts of an unfinished upload. It is safe to repeat.
	CancelUpload(ctx context.Context, place FilePlace, uploadID string) error
	// Save stores a small file at once.
	Save(ctx context.Context, place FilePlace, contentType string, content []byte) error
	// Open reads a file. The caller closes it.
	Open(ctx context.Context, place FilePlace) (io.ReadCloser, error)
	// Delete is safe to repeat.
	Delete(ctx context.Context, place FilePlace) error
}

// FileScanner looks for viruses. An error means that the file was not scanned, so it must not be
// accepted.
type FileScanner interface {
	IsInfected(ctx context.Context, content io.Reader) (bool, error)
}
