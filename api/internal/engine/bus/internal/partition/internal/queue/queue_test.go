package queue_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition/internal/queue"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func TestQueueSchedulesOneStartPerKeyAndKeepsOrder(t *testing.T) {
	tests := []struct {
		name   string
		adds   []string
		starts int
	}{
		{name: "one key", adds: []string{"a", "a"}, starts: 1},
		{name: "two keys", adds: []string{"a", "b", "a"}, starts: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := queue.New[string, int](signal.NewGauge())
			addAll(q, tt.adds)
			require.Equal(t, tt.starts, drainStarts(q))
			first, ok := q.Take("a")
			require.True(t, ok)
			require.Equal(t, 0, first)
		})
	}
}

func TestQueueDiscardRefusesLaterEvents(t *testing.T) {
	q := queue.New[string, int](signal.NewGauge())
	q.Add("a", 1)
	q.Discard()
	q.Add("a", 2)
	_, ok := q.Take("a")
	require.False(t, ok)
}

type add struct {
	key         string
	event       int
	replaceable bool
}

func apply(
	q *queue.Queue[string, int],
	adds []add,
) {
	for _, added := range adds {
		if added.replaceable {
			q.AddReplaceable(added.key, added.event)
			continue
		}
		q.Add(added.key, added.event)
	}
}

func takeAll(
	q *queue.Queue[string, int],
	key string,
) (
	events []int,
) {
	for {
		event, ok := q.Take(key)
		if !ok {
			return events
		}
		events = append(events, event)
	}
}

func TestQueueReplacesAWaitingReplaceableEvent(t *testing.T) {
	tests := []struct {
		name  string
		adds  []add
		wantA []int
		wantB []int
	}{
		{
			name:  "replaced while waiting",
			adds:  []add{{key: "a", event: 1, replaceable: true}, {key: "a", event: 2, replaceable: true}},
			wantA: []int{2},
		},
		{
			name: "facts between two replaceable events keep their order and count",
			adds: []add{
				{key: "a", event: 1},
				{key: "a", event: 2, replaceable: true},
				{key: "a", event: 3},
				{key: "a", event: 3},
				{key: "a", event: 4, replaceable: true},
			},
			wantA: []int{1, 4, 3, 3},
		},
		{
			name: "another key is untouched",
			adds: []add{
				{key: "a", event: 1, replaceable: true},
				{key: "b", event: 2, replaceable: true},
				{key: "a", event: 3, replaceable: true},
			},
			wantA: []int{3},
			wantB: []int{2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := queue.New[string, int](signal.NewGauge())
			apply(q, tt.adds)
			require.Equal(t, tt.wantA, takeAll(q, "a"))
			require.Equal(t, tt.wantB, takeAll(q, "b"))
		})
	}
}

func TestQueueNeverReplacesATakenEvent(t *testing.T) {
	q := queue.New[string, int](signal.NewGauge())
	q.AddReplaceable("a", 1)
	taken, ok := q.Take("a")
	require.True(t, ok)

	q.AddReplaceable("a", 2)

	require.Equal(t, 1, taken)
	require.Equal(t, []int{2}, takeAll(q, "a"))
}

func TestQueueDiscardRefusesLaterReplaceableEvents(t *testing.T) {
	q := queue.New[string, int](signal.NewGauge())
	apply(q, []add{
		{key: "a", event: 1, replaceable: true},
		{key: "a", event: 2},
	})

	q.Discard()
	q.AddReplaceable("a", 3)

	require.Empty(t, takeAll(q, "a"))
}

func addAll(
	q *queue.Queue[string, int],
	keys []string,
) {
	for i, key := range keys {
		q.Add(key, i)
	}
}

func drainStarts(
	q *queue.Queue[string, int],
) (
	starts int,
) {
	for {
		if _, ok := q.NextStart(); !ok {
			return starts
		}
		starts++
	}
}
