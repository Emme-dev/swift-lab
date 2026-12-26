package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeBus bool

func (b fakeBus) IsConnected() bool { return bool(b) }

func TestHealthEndpoints(t *testing.T) {
	for _, test := range []struct {
		path      string
		connected bool
		code      int
		body      string
	}{
		{"/healthz", false, http.StatusOK, `{"status":"ok"}`},
		{"/readyz", true, http.StatusOK, `{"status":"ready"}`},
		{"/readyz", false, http.StatusServiceUnavailable, `{"status":"not_ready"}`},
	} {
		response := httptest.NewRecorder()
		router := newRouter(fakeBus(test.connected), slog.New(slog.DiscardHandler))
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.code || response.Body.String() != test.body+"\n" {
			t.Errorf("%s connected=%t: got %d %s", test.path, test.connected, response.Code, response.Body)
		}
	}
}
