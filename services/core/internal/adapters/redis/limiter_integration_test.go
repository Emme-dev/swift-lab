//go:build integration

package redis

import (
	"crypto/rand"
	"os"
	"testing"
	"time"
)

func TestTwoCopiesOfTheCoreShareOneLimit(t *testing.T) {
	var copies []*Limiter
	for range 2 {
		limiter, err := NewLimiter(os.Getenv("REDIS_URL"), &clock{time.Now()}, quiet())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = limiter.Close() }()
		copies = append(copies, limiter)
	}
	key := "someone@example.test " + rand.Text()
	const window = 2 * time.Second
	for use := range 5 {
		got := copies[use%2].Use(t.Context(), key, 4, window)
		if got.Allowed != (use < 4) || got.Limit != 4 || got.Reset <= 0 || got.Reset > window {
			t.Errorf("use %d: %+v", use+1, got)
		}
	}
	if copies[0].UseIfUp(t.Context(), key, 4, window).Allowed {
		t.Error("a general limit is not counted while Redis is up")
	}
	keys, err := copies[0].client.Keys(t.Context(), "*example*").Result()
	if err != nil || len(keys) > 0 {
		t.Errorf("Redis holds an email address: %v, %v", keys, err)
	}
	time.Sleep(window)
	if !copies[0].Use(t.Context(), key, 4, window).Allowed {
		t.Error("the limit did not end")
	}
}
