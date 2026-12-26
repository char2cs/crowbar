package fanout_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func fill(
	registry *fanout.Registry,
	count int,
) {
	for range count {
		registry.Publish(fanout.Event{ID: "x", Seq: 1})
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
			require.ErrorIs(t, err, fanout.ErrResync)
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
	require.ErrorIs(t, <-errs, fanout.ErrClosed)
}

type heldSignalsCase struct {
	name     string
	capacity int
	offered  []fanout.Event
	want     []fanout.Event
}

func signalOf(
	name string,
	target string,
	payload string,
) fanout.Event {
	return fanout.Event{Name: name, Target: target, Payload: []byte(payload)}
}

func merged(
	name string,
	target string,
	payload string,
) (
	event fanout.Event,
) {
	event = signalOf(name, target, payload)
	event.Merged = true
	return event
}

func (tt heldSignalsCase) run(
	t *testing.T,
) {
	gauge := signal.NewGauge()
	registry := fanout.NewRegistry(gauge)
	s, err := registry.Subscribe(everything, tt.capacity)
	require.NoError(t, err)
	for _, event := range tt.offered {
		registry.Publish(event)
	}

	_, err = s.Next(context.Background())
	require.ErrorIs(t, err, fanout.ErrResync)

	for _, want := range tt.want {
		require.Equal(t, want, next(t, s))
	}
}

func TestOverflowKeepsSignalsAndDropsFacts(
	t *testing.T,
) {
	fact := fanout.Event{ID: "fact", Seq: 7}
	tests := []heldSignalsCase{
		{
			"queued signals survive",
			2,
			[]fanout.Event{signalOf("a", "t", "1"), fact, fact},
			[]fanout.Event{signalOf("a", "t", "1")},
		},
		{
			"one per name and target, the latest",
			2,
			[]fanout.Event{signalOf("a", "t", "1"), signalOf("a", "u", "1"), signalOf("a", "t", "2"), signalOf("b", "t", "1"), signalOf("a", "t", "3")},
			[]fanout.Event{merged("a", "t", "3"), signalOf("a", "u", "1"), signalOf("b", "t", "1")},
		},
		{
			"spaces keep apart",
			1,
			[]fanout.Event{{Name: "a", Space: "one"}, {Name: "a", Space: "two"}},
			[]fanout.Event{{Name: "a", Space: "one"}, {Name: "a", Space: "two"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestKeptSignalsComeBeforeLaterEventsAndAnotherOverflow(
	t *testing.T,
) {
	registry := fanout.NewRegistry(signal.NewGauge())
	s, err := registry.Subscribe(everything, 1)
	require.NoError(t, err)
	registry.Publish(signalOf("a", "t", "1"))
	fill(registry, 1)
	_, err = s.Next(context.Background())
	require.ErrorIs(t, err, fanout.ErrResync)
	fill(registry, 2)

	require.Equal(t, "a", next(t, s).Name)
	_, err = s.Next(context.Background())
	require.ErrorIs(t, err, fanout.ErrResync)
}
