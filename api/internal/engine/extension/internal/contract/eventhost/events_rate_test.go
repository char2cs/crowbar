package eventhost_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	witevents "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/events"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type countingEmitter struct{ count atomic.Int64 }

func (c *countingEmitter) Emit(
	_ context.Context,
	_ any,
	_ event.Fact,
) error {
	c.count.Add(1)
	return nil
}

func emitRepeatedly(
	events witevents.Host,
	clock *steppingClock,
	times int,
	step time.Duration,
) (
	last witabi.Result[witabi.Unit, wittypes.Error],
) {
	for range times {
		last, _ = events.Emit(callContext(), "git.review-changed", `{"thread":"t1"}`)
		clock.now = clock.now.Add(step)
	}
	return last
}

func emitCountingRejections(
	events witevents.Host,
	rejected *atomic.Int64,
) {
	result, err := events.Emit(callContext(), "git.review-changed", `{"thread":"t1"}`)
	if err != nil || result.Failed {
		rejected.Add(1)
	}
}

func TestEventsEmitRateLimitsPerSecond(t *testing.T) {
	tests := []struct {
		name    string
		step    time.Duration
		emits   int
		allowed int
		want    wittypes.Error
	}{
		{name: "the hundred and first within a second is unavailable", emits: 101, allowed: 100, want: wittypes.ErrorUnavailable{Value: "rate"}},
		{name: "a new second starts a new window", step: 10 * time.Millisecond, emits: 150, allowed: 150},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := &steppingClock{now: epoch()}
			emitted := &recordedFacts{}

			last := emitRepeatedly(newEvents(emitted, clock), clock, tt.emits, tt.step)

			require.Len(t, emitted.facts, tt.allowed)
			require.Equal(t, tt.want != nil, last.Failed)
			require.Equal(t, tt.want, last.Err)
		})
	}
}

func TestEventsEmitRateIsSharedAcrossGoroutines(t *testing.T) {
	emitter := &countingEmitter{}
	events := eventhost.New(owner, fakeSchemas{"git.review-changed": reviewSchema}, emitter, hostAtomic{}, &recordedErrands{}, &steppingClock{now: epoch()})
	var wait sync.WaitGroup
	var rejected atomic.Int64

	for range 150 {
		wait.Go(func() { emitCountingRejections(events, &rejected) })
	}
	wait.Wait()

	require.Equal(t, int64(100), emitter.count.Load())
	require.Equal(t, int64(50), rejected.Load())
}
