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

// Limiter counts uses. It always answers: when its store is down, it counts more strictly itself.
type Limiter interface {
	Use(ctx context.Context, key string, limit int, window time.Duration) Allowance
}
