package platform

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

func TestFailNeverShowsAnUnexpectedError(t *testing.T) {
	logger := NewLogger(io.Discard, "test")
	for name, one := range map[string]struct {
		err    error
		status int
		code   string
	}{
		"unexpected": {errors.New("secret detail"), http.StatusInternalServerError, "internal_error"},
		"too slow":   {context.DeadlineExceeded, http.StatusServiceUnavailable, "dependency_unavailable"},
		"a field":    {Invalid("name", "length", "Shorter."), http.StatusUnprocessableEntity, "validation_failed"},
	} {
		response := httptest.NewRecorder()
		Fail(response, httptest.NewRequest(http.MethodGet, "/", nil), logger, one.err)
		var body api.Error
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if response.Code != one.status || body.Code != one.code || body.Details == nil || strings.Contains(response.Body.String(), "secret") {
			t.Errorf("%s: %d %s", name, response.Code, response.Body)
		}
	}
}

func TestReadJSONIsStrict(t *testing.T) {
	read := func(kind, text string) error {
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(text))
		request.Header.Set("Content-Type", kind)
		var body struct{ Name string }
		return ReadJSON(httptest.NewRecorder(), request, &body)
	}
	if err := read("application/json; charset=utf-8", `{"name":"a"}`); err != nil {
		t.Errorf("a right body was refused: %v", err)
	}
	for name, one := range map[string][2]string{
		"wrong type":    {"text/plain", `{"name":"a"}`},
		"no type":       {"", `{"name":"a"}`},
		"unknown field": {"application/json", `{"name":"a","admin":true}`},
		"two values":    {"application/json", `{"name":"a"}{}`},
		"empty":         {"application/json", ``},
		"too large":     {"application/json", `{"name":"` + strings.Repeat("a", maxBody) + `"}`},
	} {
		var problem *Problem
		if err := read(one[0], one[1]); !errors.As(err, &problem) || problem.Status != http.StatusBadRequest {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestOnlyOurOwnPagesCanChangeSomething(t *testing.T) {
	handler := PublicAPI("https://swiftlab.example/", NewLogger(io.Discard, "test"))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, one := range []struct {
		method, origin string
		status         int
	}{
		{http.MethodPost, "https://swiftlab.example", http.StatusNoContent},
		{http.MethodPost, "https://swiftlab.example.evil.example", http.StatusBadRequest},
		{http.MethodPost, "null", http.StatusBadRequest},
		{http.MethodDelete, "", http.StatusBadRequest},
		{http.MethodGet, "", http.StatusNoContent},
	} {
		request := httptest.NewRequest(one.method, "/", nil)
		request.Header.Set("Origin", one.origin)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != one.status || response.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s from %q: %d", one.method, one.origin, response.Code)
		}
	}
}

func TestTheForwardedAddressCountsOnlyWhenSwitchedOn(t *testing.T) {
	for _, one := range []struct{ setting, remote, forwarded, want string }{
		{"", "192.0.2.1:1234", "198.51.100.9", "192.0.2.1"},
		{"false", "192.0.2.1:1234", "198.51.100.9", "192.0.2.1"},
		{"true", "192.0.2.1:1234", "203.0.113.5, 198.51.100.9", "198.51.100.9"},
		{"true", "192.0.2.1:1234", "", "192.0.2.1"},
		{"true", "192.0.2.1:1234", "nonsense", "unknown"},
		{"", "[2001:db8:1:2:3:4:5:6]:1234", "", "2001:db8:1:2::/64"},
		{"", "[::ffff:192.0.2.1]:1234", "", "192.0.2.1"},
	} {
		t.Setenv("TRUST_FORWARDED_ADDRESS", one.setting)
		addresses, err := NewAddresses()
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.RemoteAddr = one.remote
		request.Header.Set("X-Forwarded-For", one.forwarded)
		if got := addresses.Of(request); got != one.want {
			t.Errorf("%+v: got %s", one, got)
		}
	}
	t.Setenv("TRUST_FORWARDED_ADDRESS", "yes")
	if _, err := NewAddresses(); err == nil {
		t.Error("an unclear setting was accepted")
	}
}

type fixedLimiter map[string]ports.Allowance

func (l fixedLimiter) Use(_ context.Context, key string, _ int, _ time.Duration) ports.Allowance {
	return l[key]
}

func (l fixedLimiter) UseIfUp(_ context.Context, _ string, _ int, _ time.Duration) ports.Allowance {
	return ports.Allowance{Allowed: true}
}

func TestTheTightestLimitIsReported(t *testing.T) {
	limiter := fixedLimiter{
		"wide":    {Allowed: true, Limit: 60, Remaining: 50, Reset: time.Minute},
		"narrow":  {Allowed: true, Limit: 10, Remaining: 3, Reset: 1500 * time.Millisecond},
		"reached": {Limit: 5, Reset: time.Second},
	}
	use := func(keys ...string) (http.Header, error) {
		var limits []Limit
		for _, key := range keys {
			limits = append(limits, Limit{Key: key})
		}
		response := httptest.NewRecorder()
		err := UseLimits(response, httptest.NewRequest(http.MethodGet, "/", nil), limiter, limits...)
		return response.Header(), err
	}
	header, err := use("wide", "narrow")
	if err != nil || header.Get("RateLimit-Remaining") != "3" || header.Get("RateLimit-Reset") != "2" {
		t.Errorf("header %v, error %v", header, err)
	}
	for _, keys := range [][]string{{"reached", "wide"}, {"wide", "reached"}} {
		var problem *Problem
		header, err := use(keys...)
		if !errors.As(err, &problem) || problem.Status != http.StatusTooManyRequests || header.Get("RateLimit-Limit") != "5" {
			t.Errorf("%v: header %v, error %v", keys, header, err)
		}
	}
}

func TestInvitationTokensAreNotLogged(t *testing.T) {
	for path, want := range map[string]string{
		"/api/v1/auth/invitations/secret":        "/api/v1/auth/invitations/{token}",
		"/api/v1/auth/invitations/secret/accept": "/api/v1/auth/invitations/{token}/accept",
		"/api/v1/auth/session":                   "/api/v1/auth/session",
	} {
		_, lines := send(t, path, func(http.ResponseWriter, *http.Request) {})
		if len(lines) != 1 || lines[0]["path"] != want {
			t.Errorf("%s was logged as %v", path, lines)
		}
	}
}
