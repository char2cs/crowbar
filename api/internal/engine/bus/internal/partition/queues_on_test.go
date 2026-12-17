//go:build testhooks

package partition_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/idle"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition"
)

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
			gauge := idle.NewGauge()
			clock := newFakeClock()
			handler := func(
				_ context.Context,
				_ partition.Key,
				_ string,
			) partition.Outcome {
				return partition.Failed
			}
			d := partition.NewDispatcher(handler, newSink(), clock, gauge)
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan error, 1)
			go func() { done <- d.Run(ctx) }()
			for range tt.submitted {
				d.Submit(keyA(), "e")
			}
			<-clock.waited
			stuck, stop := context.WithCancel(t.Context())
			stop()
			require.Error(t, gauge.Wait(stuck))

			cancel()
			require.ErrorIs(t, <-done, context.Canceled)

			require.NoError(t, gauge.Wait(t.Context()))
		})
	}
}
