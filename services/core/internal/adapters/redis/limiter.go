// Package redis counts uses in Redis, so that every copy of the core shares the same limits.
package redis

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const (
	timeLimit      = 250 * time.Millisecond
	failuresToStop = 5
	pause          = 30 * time.Second
	mostInMemory   = 10_000
)

// Counts one use, and starts the window at the first one.
var count = redis.NewScript(`
local uses = redis.call("INCR", KEYS[1])
if uses == 1 then redis.call("PEXPIRE", KEYS[1], ARGV[1]) end
return {uses, redis.call("PTTL", KEYS[1])}`)

type window struct {
	uses int
	ends time.Time
}

// Limiter counts in Redis, and in memory while Redis is down.
type Limiter struct {
	client *redis.Client
	clock  ports.Clock
	logger *slog.Logger

	mutex       sync.Mutex
	failures    int
	pausedUntil time.Time
	windows     map[string]window
}

// NewLimiter does not wait for Redis, because the core works without it.
func NewLimiter(url string, clock ports.Clock, logger *slog.Logger) (*Limiter, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, errors.New("REDIS_URL is not a Redis address") // The reason may show the password.
	}
	options.DialTimeout, options.ReadTimeout, options.WriteTimeout = timeLimit, timeLimit, timeLimit
	options.MaxRetries = -1 // Repeating could count one use twice.
	return &Limiter{client: redis.NewClient(options), clock: clock, logger: logger, windows: map[string]window{}}, nil
}

// Close ends the connections.
func (l *Limiter) Close() error { return l.client.Close() }

// Use counts one use of a key. While Redis is down, it allows half as much.
func (l *Limiter) Use(ctx context.Context, key string, limit int, length time.Duration) ports.Allowance {
	key = hashed(key)
	if left, ok := l.tryRedis(ctx, key, limit, length); ok {
		return left
	}
	return l.useMemory(key, limit, length)
}

// UseIfUp counts one use of a key. While Redis is down, it allows everything.
func (l *Limiter) UseIfUp(ctx context.Context, key string, limit int, length time.Duration) ports.Allowance {
	if left, ok := l.tryRedis(ctx, hashed(key), limit, length); ok {
		return left
	}
	return ports.Allowance{Allowed: true}
}

func hashed(key string) string {
	// Keys may hold an email address, so only a hash leaves the core.
	sum := sha256.Sum256([]byte(key))
	return "limit:" + base64.RawURLEncoding.EncodeToString(sum[:])
}

func (l *Limiter) tryRedis(ctx context.Context, key string, limit int, length time.Duration) (ports.Allowance, bool) {
	if l.isPaused() {
		return ports.Allowance{}, false
	}
	uses, left, err := l.useRedis(ctx, key, length)
	l.note(ctx, err)
	return allowance(uses, limit, left), err == nil
}

func (l *Limiter) useRedis(ctx context.Context, key string, length time.Duration) (int, time.Duration, error) {
	// A caller who hangs up must not make Redis look broken.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*timeLimit)
	defer cancel()
	result, err := count.Run(ctx, l.client, []string{key}, length.Milliseconds()).Int64Slice()
	if err != nil {
		return 0, 0, err
	}
	if len(result) != 2 {
		return 0, 0, fmt.Errorf("redis returned %d values", len(result))
	}
	return int(result[0]), time.Duration(result[1]) * time.Millisecond, nil
}

func (l *Limiter) isPaused() bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.clock.Now().Before(l.pausedUntil)
}

func (l *Limiter) note(ctx context.Context, err error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if err == nil {
		l.failures = 0
		return
	}
	l.failures++
	l.logger.WarnContext(ctx, "Redis is down, so sign-in limits are stricter and general limits are off", "error", err)
	if l.failures >= failuresToStop {
		l.failures, l.pausedUntil = 0, l.clock.Now().Add(pause)
	}
}

func (l *Limiter) useMemory(key string, limit int, length time.Duration) ports.Allowance {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	now := l.clock.Now()
	current, known := l.windows[key]
	if !known && len(l.windows) >= mostInMemory {
		for old, window := range l.windows {
			if !window.ends.After(now) {
				delete(l.windows, old)
			}
		}
		if len(l.windows) >= mostInMemory {
			return ports.Allowance{Limit: limit, Reset: time.Minute} // Refusing is safer than forgetting.
		}
	}
	if !current.ends.After(now) {
		current = window{ends: now.Add(length)}
	}
	current.uses++
	l.windows[key] = current
	return allowance(current.uses, max(limit/2, 1), current.ends.Sub(now))
}

func allowance(uses, limit int, left time.Duration) ports.Allowance {
	return ports.Allowance{Allowed: uses <= limit, Limit: limit, Remaining: max(limit-uses, 0), Reset: left}
}
