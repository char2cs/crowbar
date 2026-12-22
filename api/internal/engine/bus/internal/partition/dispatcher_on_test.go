//go:build testhooks

package partition_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func failingHandler(
	_ context.Context,
	_ partition.Key,
	_ string,
) partition.Outcome {
	return partition.Failed
}

func runDispatcher(
	ctx context.Context,
	d *partition.Dispatcher[string],
) (
	done <-chan error,
) {
	result := make(chan error, 1)
	go func() { result <- d.Run(ctx) }()
	return result
}

func submitEvents(
	d *partition.Dispatcher[string],
	count int,
) {
	for range count {
		d.Submit(keyA(), "e")
	}
}

func TestGaugeSettlesWhenRunIsCancelledWithQueuedWork(
	t *testing.T,
) {
	tests := []struct {
		name      string
		submitted int
	}{
		{name: "one stuck event", submitted: 1},
		{name: "queued behind a stuck event", submitted: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gauge := signal.NewGauge()
			clock := newFakeClock()
			d := partition.NewDispatcher(failingHandler, newSink(), ignoreSettled, clock.After, gauge)
			ctx, cancel := context.WithCancel(t.Context())
			done := runDispatcher(ctx, d)
			submitEvents(d, tt.submitted)
			<-clock.waited
			stuck, stop := context.WithCancel(t.Context())
			stop()
			require.Error(t, d.Wait(stuck))

			cancel()
			require.ErrorIs(t, <-done, context.Canceled)

			require.NoError(t, d.Wait(t.Context()))
		})
	}
}

func TestGaugeSettlesAfterWaitingEventsWereReplaced(
	t *testing.T,
) {
	gauge := signal.NewGauge()
	clock := newFakeClock()
	d := partition.NewDispatcher(failingHandler, newSink(), ignoreSettled, clock.After, gauge)
	ctx, cancel := context.WithCancel(t.Context())
	done := runDispatcher(ctx, d)
	d.Submit(keyA(), "stuck")
	<-clock.waited
	for range 3 {
		d.SubmitReplaceable(keyA(), "latest")
	}

	require.Equal(t, int64(2), gauge.Total())
	cancel()
	require.ErrorIs(t, <-done, context.Canceled)

	require.NoError(t, d.Wait(t.Context()))
}
