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
