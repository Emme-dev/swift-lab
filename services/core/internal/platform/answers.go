package platform

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
)

const (
	maxBody     = 64 * 1024
	requestTime = 15 * time.Second
)

// Problem is an answer that explains what went wrong. Its message is safe to show.
type Problem struct {
	Status        int
	Code, Message string
	Details       []api.ErrorDetail
	RetryAfter    time.Duration
}

func (p *Problem) Error() string { return p.Code }

// Invalid says that one field breaks a rule.
func Invalid(field, code, message string) *Problem {
	return &Problem{
		Status: http.StatusUnprocessableEntity, Code: "validation_failed", Message: "Check the highlighted fields.",
		Details: []api.ErrorDetail{{Field: &field, Code: code, Message: message}},
	}
}

// Unreadable says that the request itself is wrong, not what a person typed.
func Unreadable(message string) *Problem {
	return &Problem{Status: http.StatusBadRequest, Code: "bad_request", Message: message}
}

func unexpected() *Problem {
	return &Problem{
		Status: http.StatusInternalServerError, Code: "internal_error",
		Message: "Something went wrong. Try again, or contact support with the reference code.",
	}
}

// Answer sends JSON.
func Answer(w http.ResponseWriter, r *http.Request, logger *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.ErrorContext(r.Context(), "write answer", "error", err)
	}
}

// Fail sends the error format of the contract. An error that is not a Problem is logged, and the
// caller learns only its reference code.
func Fail(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	var problem *Problem
	if !errors.As(err, &problem) {
		logger.ErrorContext(r.Context(), "request failed", "error", err)
		problem = unexpected()
		var unreachable *pgconn.ConnectError
		if errors.As(err, &unreachable) || errors.Is(err, context.DeadlineExceeded) {
			problem = &Problem{
				Status: http.StatusServiceUnavailable, Code: "dependency_unavailable", RetryAfter: 5 * time.Second,
				Message: "Swift Lab is not available for a moment. Nothing was saved. Try again soon.",
			}
		}
	}
	if problem.RetryAfter > 0 {
		w.Header().Set("Retry-After", Seconds(problem.RetryAfter))
	}
	details := problem.Details
	if details == nil {
		details = []api.ErrorDetail{}
	}
	Answer(w, r, logger, problem.Status, api.Error{
		Code: problem.Code, Message: problem.Message, Details: details, RequestId: RequestID(r.Context()),
	})
}

// Seconds rounds up, so that a caller never comes back too early.
func Seconds(duration time.Duration) string {
	return strconv.FormatInt(int64((duration+time.Second-1)/time.Second), 10)
}

// ReadJSON reads a body strictly: the right type, a limited size, one value, and no unknown field.
func ReadJSON(w http.ResponseWriter, r *http.Request, body any) error {
	return ReadLargeJSON(w, r, maxBody, body)
}

// ReadLargeJSON is ReadJSON for a body that may have more bytes than usual.
func ReadLargeJSON(w http.ResponseWriter, r *http.Request, most int64, body any) error {
	if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
		return Unreadable("Send the request as application/json.")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, most))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(body); err != nil {
		return Unreadable("The request cannot be read.") // The reason may hold what the person typed.
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return Unreadable("The request cannot be read.")
	}
	return nil
}

// PublicAPI applies the rules for every public endpoint: a time limit, no caching, and changes only
// from our own pages.
func PublicAPI(publicURL string, logger *slog.Logger) func(http.Handler) http.Handler {
	ours := strings.TrimRight(publicURL, "/")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			isRead := r.Method == http.MethodGet || r.Method == http.MethodHead
			if !isRead && r.Header.Get("Origin") != ours {
				Fail(w, r, logger, Unreadable("The request did not come from Swift Lab."))
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTime)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Conflict says that this is not possible now.
func Conflict(code, message string) *Problem {
	return &Problem{Status: http.StatusConflict, Code: code, Message: message}
}

// NothingToChange answers a change without any field.
func NothingToChange() *Problem {
	return &Problem{Status: http.StatusUnprocessableEntity, Code: "validation_failed", Message: "Send at least one change."}
}

// CheckID accepts only the form in which IDs are written in the contract.
func CheckID(field, value string) error {
	if id, err := uuid.Parse(value); err != nil || id.String() != value {
		return Invalid(field, "invalid", "This is not a valid ID.")
	}
	return nil
}

// NotFound answers for an unknown address, and for anything the caller may not know about.
func NotFound() *Problem {
	return &Problem{Status: http.StatusNotFound, Code: "not_found", Message: "This does not exist, or you cannot see it."}
}
