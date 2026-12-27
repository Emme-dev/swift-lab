package services

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

func TestPartitionsArePreparedDailyAndAgainSoonAfterAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		started := time.Now()
		var runs []time.Duration
		var logs bytes.Buffer
		go KeepPartitionsReady(ctx, func(context.Context) error {
			runs = append(runs, time.Since(started))
			if len(runs) == 2 {
				return errors.New("synthetic failure")
			}
			return nil
		}, platform.NewLogger(&logs, "test"))

		time.Sleep(50 * time.Hour)
		cancel()
		synctest.Wait()
		if want := []time.Duration{0, 24 * time.Hour, 25 * time.Hour, 49 * time.Hour}; !slices.Equal(runs, want) {
			t.Errorf("runs at %v, want %v", runs, want)
		}
		if got := strings.Count(logs.String(), `"level":"ERROR"`); got != 1 {
			t.Errorf("%d errors logged, want 1", got)
		}
	})
}
