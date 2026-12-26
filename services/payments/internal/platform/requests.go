package platform

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
	"uuid"

	"github.com/go-chi/chi/v5/middleware"
)

const (
	requestIDHeader     = "X-Request-Id"
	correlationIDHeader = "X-Correlation-Id"
)

// Requests gives each request its IDs, logs it, and turns a panic into a 500 answer. The
// correlation ID comes from the core. A missing or malformed one is replaced.
func Requests(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			id := uuid.New().String()
			ctx := context.WithValue(r.Context(), requestIDKey, id)
			ctx = WithCorrelationID(ctx, correlationID(r))
			w.Header().Set(requestIDHeader, id)
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			serve(ww, r.WithContext(ctx), next, logger)
			logRequest(ctx, logger, r, ww.Status(), started)
		})
	}
}

func correlationID(r *http.Request) string {
	id, err := uuid.Parse(r.Header.Get(correlationIDHeader))
	if err != nil {
		return uuid.New().String()
	}
	return id.String()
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
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		body := map[string]any{
			"code":      "internal_error",
			"message":   "Something went wrong. Try again, or contact support with the reference code.",
			"details":   []any{},
			"requestId": RequestID(r.Context()),
		}
		if err := json.NewEncoder(w).Encode(body); err != nil {
			logger.ErrorContext(r.Context(), "write error answer", "error", err)
		}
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
		"path", r.URL.Path,
		"status", status,
		"duration_ms", time.Since(started).Milliseconds(),
	)
}
