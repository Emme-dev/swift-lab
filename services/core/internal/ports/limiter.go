package ports

import (
	"context"
	"time"
)

// Allowance is what is left of a limit after one more use.
type Allowance struct {
	Allowed          bool
	Limit, Remaining int
	Reset            time.Duration
}

// Limiter counts uses. It always answers.
type Limiter interface {
	Use(ctx context.Context, key string, limit int, window time.Duration) Allowance
	// UseIfUp is for limits that protect against load, not against guessing. It allows everything
	// while the store is down.
	UseIfUp(ctx context.Context, key string, limit int, window time.Duration) Allowance
}
