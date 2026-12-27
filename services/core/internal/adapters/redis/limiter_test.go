package redis

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

func TestWithoutRedisTheLimitIsHalfAndStillEnds(t *testing.T) {
	now := &clock{time.Now()}
	limiter, err := NewLimiter("redis://127.0.0.1:1", now, quiet()) // Nothing listens there.
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = limiter.Close() }()
	for use := range 6 {
		got := limiter.Use(t.Context(), "someone", 10, time.Minute)
		if got.Allowed != (use < 5) || got.Limit != 5 {
			t.Errorf("use %d: %+v", use+1, got)
		}
	}
	if !limiter.Use(t.Context(), "someone else", 10, time.Minute).Allowed {
		t.Error("one key used up the limit of another")
	}
	if !limiter.isPaused() {
		t.Error("Redis is still asked for every request")
	}
	now.now = now.now.Add(time.Minute)
	if limiter.isPaused() || !limiter.Use(t.Context(), "someone", 10, time.Minute).Allowed {
		t.Error("the limit did not end")
	}
}

func TestWithoutRedisGeneralLimitsAreOff(t *testing.T) {
	limiter, err := NewLimiter("redis://127.0.0.1:1", &clock{time.Now()}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = limiter.Close() }()
	for use := range failuresToStop + 2 {
		if got := limiter.UseIfUp(t.Context(), "someone", 1, time.Minute); !got.Allowed || got.Limit != 0 {
			t.Errorf("use %d: %+v", use+1, got)
		}
	}
	if len(limiter.windows) != 0 {
		t.Error("general limits fill the memory of the sign-in limits")
	}
}

func TestMemoryDoesNotGrowForever(t *testing.T) {
	now := &clock{time.Now()}
	limiter := &Limiter{clock: now, windows: map[string]window{}}
	for i := range mostInMemory {
		limiter.windows[time.Duration(i).String()] = window{1, now.now.Add(time.Second)}
	}
	if limiter.useMemory("new", 10, time.Minute).Allowed {
		t.Error("a new key was accepted while memory is full")
	}
	now.now = now.now.Add(time.Second)
	if !limiter.useMemory("new", 10, time.Minute).Allowed || len(limiter.windows) != 1 {
		t.Errorf("%d windows are left", len(limiter.windows))
	}
}

func TestAWrongAddressIsNotShown(t *testing.T) {
	_, err := NewLimiter("http://:synthetic-password@redis", &clock{}, quiet())
	if err == nil || strings.Contains(err.Error(), "synthetic-password") {
		t.Errorf("error = %v", err)
	}
}
