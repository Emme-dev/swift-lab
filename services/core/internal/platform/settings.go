// Package platform holds the start-up settings, logs and request IDs that every module shares.
package platform

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// RequireSettings reads environment variables. The error names every one that is missing, and never
// shows a value.
func RequireSettings(names ...string) (map[string]string, error) {
	values := make(map[string]string, len(names))
	var missing []string
	for _, name := range names {
		value := strings.TrimSpace(os.Getenv(name))
		if value == "" {
			missing = append(missing, name)
		}
		values[name] = value
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing settings: %s", strings.Join(missing, ", "))
	}
	return values, nil
}

// SystemClock tells the real time.
type SystemClock struct{}

// Now returns the current time.
func (SystemClock) Now() time.Time { return time.Now() }
