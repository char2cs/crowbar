//go:build testhooks

package fanout_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fault"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func settled(
	t *testing.T,
	registry *fanout.Registry,
) bool {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return registry.Wait(ctx) == nil
}

func TestGaugeSettlesAfterSubscriberDropsQueuedEvents(
	t *testing.T,
) {
	tests := []struct {
		name     string
		capacity int
		publish  int
		act      func(t *testing.T, s *fanout.Subscriber)
	}{
		{
			name: "closed with queued events", capacity: 5, publish: 3,
			act: func(
				_ *testing.T,
				s *fanout.Subscriber,
			) {
				s.Close()
			},
		},
		{
			name: "overflowed", capacity: 2, publish: 3,
			act: func(
				t *testing.T,
				s *fanout.Subscriber,
			) {
				_, err := s.Next(t.Context())
				require.ErrorIs(t, err, fault.ErrResync)
			},
		},
		{
			name: "delivered then settled", capacity: 5, publish: 2,
			act: func(
				t *testing.T,
				s *fanout.Subscriber,
			) {
				for range 2 {
					_, err := s.Next(t.Context())
					require.NoError(t, err)
					s.Settled()
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gauge := signal.NewGauge()
			registry := fanout.NewRegistry(gauge)
			s, err := registry.Subscribe(everything, tt.capacity)
			require.NoError(t, err)
			fill(registry, tt.publish)

			tt.act(t, s)

			require.True(t, settled(t, registry))
		})
	}
}
