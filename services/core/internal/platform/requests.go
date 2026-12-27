package platform

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
	"uuid"

	"github.com/go-chi/chi/v5/middleware"
)

const requestIDHeader = "X-Request-Id"

// Requests gives each request its IDs, logs it, and turns a panic into a 500 answer. The core is
// public, so IDs sent by the caller are ignored.
func Requests(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			id := uuid.New().String()
			ctx := context.WithValue(r.Context(), requestIDKey, id)
			ctx = WithCorrelationID(ctx, uuid.New().String())
			w.Header().Set(requestIDHeader, id)
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			serve(ww, r.WithContext(ctx), next, logger)
			logRequest(ctx, logger, r, ww.Status(), started)
		})
	}
}

func serve(w middleware.WrapResponseWriter, r *http.Request, next http.Handler, logger *slog.Logger) {
	defer func() {
		cause := recover()
		if cause == nil {
			return
		}
		if cause == http.ErrAbortHandler {
			panic(cause)
		}
		logger.ErrorContext(r.Context(), "request failed unexpectedly", "panic", cause, "stack", string(debug.Stack()))
		if w.Status() != 0 {
			return // The answer has already started.
		}
		Fail(w, r, logger, unexpected())
	}()
	next.ServeHTTP(w, r)
}

func logRequest(ctx context.Context, logger *slog.Logger, r *http.Request, status int, started time.Time) {
	if status == 0 {
		status = http.StatusOK
	}
	level := slog.LevelInfo
	if status < http.StatusBadRequest && (r.URL.Path == "/healthz" || r.URL.Path == "/readyz") {
		level = slog.LevelDebug // These arrive every few seconds.
	}
	logger.Log(ctx, level, "http request",
		"method", r.Method,
		"path", loggedPath(r.URL.Path),
		"status", status,
		"duration_ms", time.Since(started).Milliseconds(),
	)
}

// loggedPath leaves out the token of an invitation.
func loggedPath(path string) string {
	before, rest, found := strings.Cut(path, "/invitations/")
	if !found {
		return path
	}
	if _, action, found := strings.Cut(rest, "/"); found {
		return before + "/invitations/{token}/" + action
	}
	return before + "/invitations/{token}"
}
