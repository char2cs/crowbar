package fanout_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fault"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func everything(
	event fanout.Event,
) (
	wanted bool,
) {
	return true
}

func inSpace(
	space string,
) fanout.Filter {
	return func(event fanout.Event) bool { return event.Space == space }
}

func next(
	t *testing.T,
	s *fanout.Subscriber,
) fanout.Event {
	t.Helper()
	event, err := s.Next(context.Background())
	require.NoError(t, err)
	return event
}

func TestSubscribeRejectsInvalidArguments(
	t *testing.T,
) {
	tests := []struct {
		name     string
		filter   fanout.Filter
		capacity int
		want     error
	}{
		{"no filter", nil, 1, fault.ErrNoFilter},
		{"zero capacity", everything, 0, fault.ErrCapacity},
		{"negative capacity", everything, -1, fault.ErrCapacity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fanout.NewRegistry(signal.NewGauge()).Subscribe(tt.filter, tt.capacity)
			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestPublishDeliversToMatchingSubscribersInOrder(
	t *testing.T,
) {
	registry := fanout.NewRegistry(signal.NewGauge())
	a, err := registry.Subscribe(inSpace("a"), 8)
	require.NoError(t, err)
	b, err := registry.Subscribe(inSpace("b"), 8)
	require.NoError(t, err)
	all, err := registry.Subscribe(everything, 8)
	require.NoError(t, err)
	registry.Publish(fanout.Event{ID: "1", Space: "a"})
	registry.Publish(fanout.Event{ID: "2", Space: "b"})
	registry.Publish(fanout.Event{ID: "3", Space: "a"})
	require.Equal(t, "1", next(t, a).ID)
	require.Equal(t, "3", next(t, a).ID)
	require.Equal(t, "2", next(t, b).ID)
	require.Equal(t, "1", next(t, all).ID)
	require.Equal(t, "2", next(t, all).ID)
	require.Equal(t, "3", next(t, all).ID)
}

func TestDeliveryKeepsTraceAndCausation(
	t *testing.T,
) {
	registry := fanout.NewRegistry(signal.NewGauge())
	s, err := registry.Subscribe(everything, 1)
	require.NoError(t, err)
	want := fanout.Event{
		Source:    "agents.db",
		Seq:       7,
		ID:        "id-1",
		Name:      "thread.changed",
		Space:     "space-1",
		Trace:     "t-9",
		Causation: []string{"a", "b", "c"},
		Payload:   []byte{0, 255},
	}
	registry.Publish(want)
	require.Equal(t, want, next(t, s))
}

func TestPublishNeverBlocksOnAStuckSubscriber(
	t *testing.T,
) {
	registry := fanout.NewRegistry(signal.NewGauge())
	stuck, err := registry.Subscribe(everything, 2)
	require.NoError(t, err)
	healthy, err := registry.Subscribe(everything, 100)
	require.NoError(t, err)
	published := make(chan struct{})
	go func() {
		defer close(published)
		for range 50 {
			registry.Publish(fanout.Event{ID: "x"})
		}
	}()
	<-published
	_, err = stuck.Next(context.Background())
	require.ErrorIs(t, err, fault.ErrResync)
	for range 50 {
		require.Equal(t, "x", next(t, healthy).ID)
	}
}

func TestClosedSubscriberReceivesNothing(
	t *testing.T,
) {
	registry := fanout.NewRegistry(signal.NewGauge())
	s, err := registry.Subscribe(everything, 1)
	require.NoError(t, err)
	s.Close()
	s.Close()
	registry.Publish(fanout.Event{ID: "1"})
	_, err = s.Next(context.Background())
	require.ErrorIs(t, err, fault.ErrClosed)
}
