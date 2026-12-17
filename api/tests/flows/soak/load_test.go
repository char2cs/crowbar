package soak_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

type burstClock struct{}

func (burstClock) Now() time.Time {
	return time.Unix(0, 0)
}

func (burstClock) Ticker(
	time.Duration,
) (
	<-chan time.Time,
	func(),
) {
	ticks := make(chan time.Time)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case ticks <- time.Unix(0, 0):
			case <-done:
				return
			}
		}
	}()
	return ticks, func() { close(done) }
}

func TestLoadRunsEveryCycleUntilTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var counts [3]atomic.Int64
	cycles := make([]soak.Cycle, len(counts))
	for index := range cycles {
		cycles[index] = soak.Cycle{Name: "cycle", Run: func(context.Context, soak.Flow) error {
			if counts[index].Add(1) >= 5 && counts[0].Load() >= 5 && counts[1].Load() >= 5 && counts[2].Load() >= 5 {
				cancel()
			}
			return nil
		}}
	}
	load := soak.Load{Flow: soak.Flow{Clock: burstClock{}}, Cycles: cycles, Workers: 2, Every: time.Millisecond}

	require.NoError(t, load.Run(ctx))

	for index := range counts {
		assert.GreaterOrEqual(t, counts[index].Load(), int64(5))
	}
}

func TestLoadReportsCycleFailuresButNotTheOnesCausedByTheEnd(t *testing.T) {
	boom := errors.New("boom")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var failed atomic.Bool
	cycles := []soak.Cycle{{Name: "flaky", Run: func(ctx context.Context, _ soak.Flow) error {
		if failed.CompareAndSwap(false, true) {
			return boom
		}
		cancel()
		return ctx.Err()
	}}}
	load := soak.Load{Flow: soak.Flow{Clock: burstClock{}}, Cycles: cycles, Workers: 1, Every: time.Millisecond}

	err := load.Run(ctx)

	require.ErrorIs(t, err, boom)
	assert.NotErrorIs(t, err, context.Canceled)
}
