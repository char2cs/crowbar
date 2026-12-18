package eventhost_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost/eventtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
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
	events eventhost.Events,
	clock *eventtest.SteppingClock,
	times int,
	step time.Duration,
) (
	last runtime.Result[runtime.Unit, runtime.Error],
) {
	for range times {
		last, _ = events.Emit(storagetest.CallContext(), "git.review-changed", `{"thread":"t1"}`)
		clock.Current = clock.Current.Add(step)
	}
	return last
}

func emitCountingRejections(
	events eventhost.Events,
	rejected *atomic.Int64,
) {
	result, err := events.Emit(storagetest.CallContext(), "git.review-changed", `{"thread":"t1"}`)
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
		want    runtime.Error
	}{
		{name: "the hundred and first within a second is unavailable", emits: 101, allowed: 100, want: runtime.ErrorUnavailable{Value: "rate"}},
		{name: "a new second starts a new window", step: 10 * time.Millisecond, emits: 150, allowed: 150},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := &eventtest.SteppingClock{Current: scopetest.Epoch()}
			emitted := &eventtest.RecordedFacts{}

			last := emitRepeatedly(eventtest.NewEvents(emitted, clock), clock, tt.emits, tt.step)

			require.Len(t, emitted.Facts, tt.allowed)
			require.Equal(t, tt.want != nil, last.Failed)
			require.Equal(t, tt.want, last.Err)
		})
	}
}

func TestEventsEmitRateIsSharedAcrossGoroutines(t *testing.T) {
	emitter := &countingEmitter{}
	events := eventhost.New(storagetest.Owner, eventtest.FakeSchemas{"git.review-changed": eventtest.ReviewSchema}, emitter, eventtest.NewHostAtomic(), &eventtest.SteppingClock{Current: scopetest.Epoch()})
	var wait sync.WaitGroup
	var rejected atomic.Int64

	for range 150 {
		wait.Go(func() { emitCountingRejections(events, &rejected) })
	}
	wait.Wait()

	require.Equal(t, int64(100), emitter.count.Load())
	require.Equal(t, int64(50), rejected.Load())
}
