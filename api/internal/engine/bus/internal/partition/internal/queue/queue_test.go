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
			for i, key := range tt.adds {
				q.Add(key, i)
			}
			starts := 0
			for {
				if _, ok := q.NextStart(); !ok {
					break
				}
				starts++
			}
			require.Equal(t, tt.starts, starts)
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
