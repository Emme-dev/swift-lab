// Package handlers serves the SOP endpoints (docs/API.md sections 6 and 7).
package handlers

import (
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	authhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/handlers"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	processes "github.com/swift-lab/swift-lab/services/core/internal/modules/blueprints/services"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/intake/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/intake/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const (
	// Pasted text of 500,000 characters, which can have four bytes each, with its escapes.
	maxBody = 3 << 20
	// Two scans of a minute each, and the time to join and read the file.
	checkTime = 150 * time.Second
)

var hash = regexp.MustCompile(`^[0-9a-f]{64}$`)

type handlers struct {
	documents *services.Documents
	limiter   ports.Limiter
	logger    *slog.Logger
}

// Register adds the endpoints.
func Register(guard *authhttp.Guard, documents *services.Documents, limiter ports.Limiter, logger *slog.Logger) {
	h := handlers{documents, limiter, logger}
	guard.CreateLarge("/sop-documents", maxBody, authhttp.Owner, h.create)
	guard.Repeat("/sop-documents/{documentId}/upload-links", authhttp.Owner, h.links)
	guard.Change(http.MethodPost, "/sop-documents/{documentId}/complete", authhttp.Owner, authhttp.TakesUpTo(checkTime, h.complete))
	guard.Create("/intake-jobs", authhttp.Owner, h.startJob)
}

func (h handlers) explain(r *http.Request, err error) error {
	if errors.Is(err, services.ErrUnavailable) {
		h.logger.ErrorContext(r.Context(), "a file was not stored or checked", "error", err)
	}
	refused := func(code, message string) *platform.Problem {
		return &platform.Problem{Status: http.StatusUnprocessableEntity, Code: code, Message: message}
	}
	for known, problem := range map[error]*platform.Problem{
		services.ErrNoDocument:  platform.NotFound(),
		processes.ErrNoProcess:  platform.NotFound(),
		services.ErrInfected:    refused("file_infected", "This file may contain a virus, so it was deleted. Scan your computer, then upload a clean copy."),
		services.ErrRefused:     platform.Conflict("invalid_state", "This file was refused. Start a new upload."),
		services.ErrFinished:    platform.Conflict("invalid_state", "This upload is already finished."),
		services.ErrIncomplete:  platform.Conflict("invalid_state", "Some parts of the file have not arrived. Continue the upload."),
		services.ErrNotChecked:  platform.Conflict("invalid_state", "This SOP has not been checked yet. Finish the upload first."),
		services.ErrJobRunning:  platform.Conflict("invalid_state", "This SOP is already being processed."),
		services.ErrUnavailable: {Status: http.StatusServiceUnavailable, Code: "dependency_unavailable", RetryAfter: 30 * time.Second, Message: "Files cannot be stored or checked at the moment. Try again soon."},
		domain.ErrInvalidName:   platform.Invalid("name", "invalid", "Enter a name of 1 to 200 characters."),
		domain.ErrEmpty:         refused("validation_failed", "The SOP is empty, or holds characters that are not text."),
		domain.ErrTooLarge:      {Status: http.StatusRequestEntityTooLarge, Code: "file_too_large", Message: "The SOP is too large. A file can have 25 MB, and pasted text 500,000 characters."},
		domain.ErrWrongType:     refused("file_type_not_allowed", "Upload a PDF or a Word file (.docx) without macros."),
		domain.ErrChanged:       refused("file_changed", "The file changed while it was being uploaded. Upload it again."),
	} {
		if errors.Is(err, known) {
			return problem
		}
	}
	return err
}

func (h handlers) limit(w http.ResponseWriter, r *http.Request, what string, caller auth.Principal) error {
	return platform.UseLimits(w, r, h.limiter, platform.Limit{Key: what + "/" + caller.UserID.String(), Uses: 60, Window: time.Hour, OnlyLoad: true})
}

func (h handlers) answer(w http.ResponseWriter, r *http.Request, status int, document services.Document, err error) error {
	if err != nil {
		return h.explain(r, err)
	}
	platform.Answer(w, r, h.logger, status, api.SopDocument{
		Id: document.ID, ProcessId: document.ProcessID, Name: document.Name, ContentType: document.ContentType,
		SizeBytes: int(document.SizeBytes), ScanStatus: api.SopDocumentScanStatus(document.ScanStatus),
		UploadedBy: api.Ref{Id: document.UploadedBy, Name: document.UploaderName}, CreatedAt: document.CreatedAt,
	})
	return nil
}

// The two forms that the contract allows.
type newDocument struct {
	ProcessID   string  `json:"processId"`
	Name        string  `json:"name"`
	ContentType *string `json:"contentType"`
	SizeBytes   *int64  `json:"sizeBytes"`
	SHA256      *string `json:"sha256"`
	Text        *string `json:"text"`
}

func (h handlers) create(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	var body newDocument
	if err := platform.ReadLargeJSON(w, r, maxBody, &body); err != nil {
		return err
	}
	isFile := body.ContentType != nil && body.SizeBytes != nil && body.SHA256 != nil && body.Text == nil
	isText := body.ContentType == nil && body.SizeBytes == nil && body.SHA256 == nil && body.Text != nil
	if !isFile && !isText {
		return platform.Unreadable("Send either the type, size and hash of a file, or text.")
	}
	if err := platform.CheckID("processId", body.ProcessID); err != nil {
		return err
	}
	if err := h.limit(w, r, "uploads", caller); err != nil {
		return err
	}
	var document services.Document
	var err error
	if isText {
		document, err = h.documents.Paste(r.Context(), caller, body.ProcessID, body.Name, *body.Text)
	} else {
		if !hash.MatchString(*body.SHA256) {
			return platform.Invalid("sha256", "invalid", "This is not a SHA-256 hash.")
		}
		sum, decodeErr := hex.DecodeString(*body.SHA256)
		if decodeErr != nil {
			return decodeErr
		}
		document, err = h.documents.Announce(r.Context(), caller, services.NewFile{
			ProcessID: body.ProcessID, Name: body.Name, ContentType: *body.ContentType, Size: *body.SizeBytes, Hash: sum,
		})
	}
	if errors.Is(err, processes.ErrNoProcess) {
		return platform.Invalid("processId", "not_found", "This process does not exist, or you cannot see it.")
	}
	return h.answer(w, r, http.StatusCreated, document, err)
}

func (h handlers) links(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	id, err := authhttp.PathID(r, "documentId")
	if err != nil {
		return err
	}
	links, err := h.documents.Links(r.Context(), caller, id)
	if err != nil {
		return h.explain(r, err)
	}
	answer := api.UploadLinks{PartSizeBytes: domain.PartSize, ExpiresAt: links.Expires}
	for _, part := range links.Parts {
		one := struct {
			IsUploaded bool    `json:"isUploaded"`
			PartNumber int     `json:"partNumber"`
			Url        *string `json:"url,omitempty"`
		}{IsUploaded: part.Link == "", PartNumber: part.Number}
		if part.Link != "" {
			one.Url = &part.Link
		}
		answer.Parts = append(answer.Parts, one)
	}
	platform.Answer(w, r, h.logger, http.StatusOK, answer)
	return nil
}

func (h handlers) complete(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	id, err := authhttp.PathID(r, "documentId")
	if err != nil {
		return err
	}
	if err := h.limit(w, r, "file-checks", caller); err != nil {
		return err
	}
	document, err := h.documents.Finish(r.Context(), caller, id)
	return h.answer(w, r, http.StatusOK, document, err)
}
