package handlers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
)

// The server and the public API end other requests after 15 seconds, here after 100 milliseconds.
func TestSlowWorkHasItsOwnTimeLimit(t *testing.T) {
	const usual, work = 100 * time.Millisecond, 400 * time.Millisecond
	for name, test := range map[string]struct {
		limit time.Duration
		want  error
	}{"enough time": {time.Minute, nil}, "too slow": {200 * time.Millisecond, context.DeadlineExceeded}} {
		slow := TakesUpTo(test.limit, func(_ http.ResponseWriter, r *http.Request, _ services.Principal) error {
			select {
			case <-r.Context().Done():
				return r.Context().Err()
			case <-time.After(work):
				return nil
			}
		})
		server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), usual)
			defer cancel()
			if err := slow(w, r.WithContext(ctx), services.Principal{}); err != test.want {
				t.Errorf("%s: %v, want %v", name, err, test.want)
			}
			_, _ = io.WriteString(w, "answered")
		}))
		server.Config.ReadTimeout = usual
		server.Start()
		response, err := http.Post(server.URL, "application/json", strings.NewReader("{}"))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if text, err := io.ReadAll(response.Body); err != nil || string(text) != "answered" {
			t.Errorf("%s: %q, %v", name, text, err)
		}
		_ = response.Body.Close()
		server.Close()
	}
}
