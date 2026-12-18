package fanout_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fault"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func fill(
	registry *fanout.Registry,
	count int,
) {
	for range count {
		registry.Publish(fanout.Event{ID: "x"})
	}
}

func TestOverflowDropsQueueAndReportsResyncOnce(
	t *testing.T,
) {
	tests := []struct {
		name      string
		capacity  int
		published int
	}{
		{"one over", 3, 4},
		{"far over", 1, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := fanout.NewRegistry(signal.NewGauge())
			s, err := registry.Subscribe(everything, tt.capacity)
			require.NoError(t, err)
			fill(registry, tt.published)
			_, err = s.Next(context.Background())
			require.ErrorIs(t, err, fault.ErrResync)
			registry.Publish(fanout.Event{ID: "after"})
			require.Equal(t, "after", next(t, s).ID)
		})
	}
}

func TestExactlyFullQueueDoesNotResync(
	t *testing.T,
) {
	registry := fanout.NewRegistry(signal.NewGauge())
	s, err := registry.Subscribe(everything, 3)
	require.NoError(t, err)
	fill(registry, 3)
	for range 3 {
		require.Equal(t, "x", next(t, s).ID)
	}
}

func TestNextWaitsForAnEventAndHonoursContext(
	t *testing.T,
) {
	registry := fanout.NewRegistry(signal.NewGauge())
	s, err := registry.Subscribe(everything, 1)
	require.NoError(t, err)
	got := make(chan fanout.Event, 1)
	go func() {
		event, _ := s.Next(context.Background())
		got <- event
	}()
	registry.Publish(fanout.Event{ID: "late"})
	require.Equal(t, "late", (<-got).ID)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = s.Next(ctx)
	require.ErrorIs(t, err, context.Canceled)
}

func TestCloseWakesABlockedNext(
	t *testing.T,
) {
	registry := fanout.NewRegistry(signal.NewGauge())
	s, err := registry.Subscribe(everything, 1)
	require.NoError(t, err)
	errs := make(chan error, 1)
	go func() {
		_, err := s.Next(context.Background())
		errs <- err
	}()
	s.Close()
	require.ErrorIs(t, <-errs, fault.ErrClosed)
}
