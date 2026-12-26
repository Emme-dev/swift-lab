package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

var errDown = errors.New("database is down")

type fakeBus bool

func (b fakeBus) IsConnected() bool { return bool(b) }

type fakeDatabase struct{ err error }

func (d fakeDatabase) Ping(context.Context) error { return d.err }

func TestHealthEndpoints(t *testing.T) {
	for _, test := range []struct {
		path      string
		connected bool
		database  error
		code      int
		body      string
	}{
		{"/healthz", false, errDown, http.StatusOK, `{"status":"ok"}`},
		{"/readyz", true, nil, http.StatusOK, `{"status":"ready"}`},
		{"/readyz", false, nil, http.StatusServiceUnavailable, `{"status":"not_ready"}`},
		{"/readyz", true, errDown, http.StatusServiceUnavailable, `{"status":"not_ready"}`},
	} {
		response := httptest.NewRecorder()
		router := newRouter(fakeDatabase{test.database}, fakeBus(test.connected), slog.New(slog.DiscardHandler))
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.code || response.Body.String() != test.body+"\n" {
			t.Errorf("%s connected=%t database=%v: got %d %s", test.path, test.connected, test.database, response.Code, response.Body)
		}
	}
}
