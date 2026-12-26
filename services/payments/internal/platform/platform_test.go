package platform

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"
)

const sentID = "0f8b1c1e-6f0e-4b0e-9d55-2f6f0c0d9a11"

func TestRequireSettingsNamesEveryMissingOne(t *testing.T) {
	t.Setenv("TEST_PRESENT", "visible-value")
	t.Setenv("TEST_BLANK", "  ")
	_, err := RequireSettings("TEST_PRESENT", "TEST_BLANK", "TEST_ABSENT")
	if err == nil || err.Error() != "missing settings: TEST_BLANK, TEST_ABSENT" {
		t.Fatalf("error = %v", err)
	}
	values, err := RequireSettings("TEST_PRESENT")
	if err != nil || values["TEST_PRESENT"] != "visible-value" {
		t.Fatalf("values = %v, error = %v", values, err)
	}
}

// send runs one request and returns the answer and the log lines.
func send(t *testing.T, path, sentCorrelationID string, handler http.HandlerFunc) (*httptest.ResponseRecorder, []map[string]any) {
	t.Helper()
	var output bytes.Buffer
	logger := NewLogger(&output, "test")
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("X-Request-Id", sentID)
	request.Header.Set("X-Correlation-Id", sentCorrelationID)
	response := httptest.NewRecorder()
	Requests(logger)(handler).ServeHTTP(response, request)

	var lines []map[string]any
	for line := range strings.Lines(output.String()) {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %v", err)
		}
		lines = append(lines, entry)
	}
	return response, lines
}

func TestRequestsKeepsOnlyAValidCorrelationID(t *testing.T) {
	for _, sent := range []string{sentID, "", "not-an-id\nforged line"} {
		var correlationID string
		response, lines := send(t, "/orders", sent, func(_ http.ResponseWriter, r *http.Request) {
			correlationID = CorrelationID(r.Context())
		})
		if len(lines) != 1 {
			t.Fatalf("log lines = %d, want 1", len(lines))
		}
		if _, err := uuid.Parse(correlationID); err != nil {
			t.Errorf("correlation ID = %q, want a UUID", correlationID)
		}
		if kept := correlationID == sentID; kept != (sent == sentID) {
			t.Errorf("sent %q, got %q", sent, correlationID)
		}
		requestID := response.Header().Get("X-Request-Id")
		if _, err := uuid.Parse(requestID); err != nil || requestID == sentID {
			t.Errorf("request ID = %q, want a new UUID", requestID)
		}
		entry := lines[0]
		if entry["request_id"] != requestID || entry["correlation_id"] != correlationID || entry["service"] != "test" {
			t.Errorf("log entry = %v", entry)
		}
		if _, found := entry["duration_ms"]; !found {
			t.Error("duration is missing")
		}
	}
}

func TestRequestsTurnsPanicIntoError(t *testing.T) {
	response, lines := send(t, "/orders", sentID, func(http.ResponseWriter, *http.Request) { panic("secret detail") })
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", response.Code)
	}
	if strings.Contains(response.Body.String(), "secret detail") {
		t.Error("the answer shows internal detail")
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("answer is not JSON: %v", err)
	}
	if body["requestId"] != response.Header().Get("X-Request-Id") {
		t.Errorf("requestId = %v", body["requestId"])
	}
	if len(lines) != 2 {
		t.Errorf("log lines = %d, want the failure and the request", len(lines))
	}
}

func TestHealthChecksAreLoggedOnlyWhenTheyFail(t *testing.T) {
	if _, lines := send(t, "/readyz", sentID, func(http.ResponseWriter, *http.Request) {}); len(lines) != 0 {
		t.Errorf("log lines = %d, want 0", len(lines))
	}
	failing := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }
	if _, lines := send(t, "/readyz", sentID, failing); len(lines) != 1 {
		t.Errorf("log lines = %d, want 1", len(lines))
	}
}
