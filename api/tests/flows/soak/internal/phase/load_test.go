package phase_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/cycle"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/phase"
)

func countingCycle(
	counts *[3]atomic.Int64,
	index int,
	cancel context.CancelFunc,
) func(
	ctx context.Context,
	flow harness.Flow,
) error {
	return func(
		_ context.Context,
		_ harness.Flow,
	) error {
		counts[index].Add(1)
		if everyCycleRanFiveTimes(counts) {
			cancel()
		}
		return nil
	}
}

func everyCycleRanFiveTimes(
	counts *[3]atomic.Int64,
) bool {
	for index := range counts {
		if counts[index].Load() < 5 {
			return false
		}
	}
	return true
}

func TestLoadRunsEveryCycleUntilTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var counts [3]atomic.Int64
	cycles := make([]cycle.Cycle, len(counts))
	for index := range cycles {
		cycles[index] = cycle.Cycle{Name: "cycle", Run: countingCycle(&counts, index, cancel)}
	}
	load := phase.Load{Flow: harness.Flow{Clock: double.TickingClock{At: time.Unix(0, 0)}}, Cycles: cycles, Workers: 2, Every: time.Millisecond}

	require.NoError(t, load.Run(ctx))

	for index := range counts {
		assert.GreaterOrEqual(t, counts[index].Load(), int64(5))
	}
}

func failOnceThenCancel(
	failed *atomic.Bool,
	failure error,
	cancel context.CancelFunc,
) func(
	ctx context.Context,
	flow harness.Flow,
) error {
	return func(
		ctx context.Context,
		_ harness.Flow,
	) error {
		if failed.CompareAndSwap(false, true) {
			return failure
		}
		cancel()
		return ctx.Err()
	}
}

func TestLoadReportsCycleFailuresButNotTheOnesCausedByTheEnd(t *testing.T) {
	boom := errors.New("boom")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var failed atomic.Bool
	cycles := []cycle.Cycle{{Name: "flaky", Run: failOnceThenCancel(&failed, boom, cancel)}}
	load := phase.Load{Flow: harness.Flow{Clock: double.TickingClock{At: time.Unix(0, 0)}}, Cycles: cycles, Workers: 1, Every: time.Millisecond}

	err := load.Run(ctx)

	require.ErrorIs(t, err, boom)
	assert.NotErrorIs(t, err, context.Canceled)
}
