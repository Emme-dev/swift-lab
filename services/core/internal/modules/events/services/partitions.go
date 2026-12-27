package services

import (
	"context"
	"log/slog"
	"time"
)

const (
	partitionInterval = 24 * time.Hour
	partitionRetry    = time.Hour
	partitionTimeout  = time.Minute
)

// KeepPartitionsReady prepares the event log's coming months now and once a day, until the context
// ends. Three months are ready in advance, so a failure is an alert long before events are refused.
func KeepPartitionsReady(ctx context.Context, prepare func(context.Context) error, logger *slog.Logger) {
	for {
		wait := partitionInterval
		attempt, cancel := context.WithTimeout(ctx, partitionTimeout)
		err := prepare(attempt)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			logger.ErrorContext(ctx, "prepare event log partitions", "error", err)
			wait = partitionRetry
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
