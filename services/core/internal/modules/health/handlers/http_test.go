package handlers

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type readyDatabase struct{}

func (readyDatabase) Ping(context.Context) error { return nil }

type readyMessageBus struct{}

func (readyMessageBus) IsConnected() bool { return true }

func TestHealthEndpoint(t *testing.T) {
	router := NewRouter(readyDatabase{}, readyMessageBus{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content type = %q, want application/json", got)
	}
}

func TestReadinessEndpoint(t *testing.T) {
	router := NewRouter(readyDatabase{}, disconnectedMessageBus{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

type disconnectedMessageBus struct{}

func (disconnectedMessageBus) IsConnected() bool { return false }
