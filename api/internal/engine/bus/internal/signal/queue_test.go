package signal_test

import (
	"context"
	"go/build"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func drain(
	t *testing.T,
	q *signal.Queue,
	n int,
) (
	got []signal.Signal,
) {
	t.Helper()
	for range n {
		s, err := q.Next(context.Background())
		require.NoError(t, err)
		got = append(got, s)
	}
	return got
}

func assertCoalesced(
	t *testing.T,
	push []signal.Signal,
	want []signal.Signal,
) {
	t.Helper()
	q := signal.NewQueue(signal.NewGauge())
	for _, s := range push {
		q.Push(s)
	}
	require.Equal(t, want, drain(t, q, len(want)))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := q.Next(ctx)
	require.ErrorIs(t, err, context.Canceled)
}

func TestQueueCoalescesPerTarget(t *testing.T) {
	tests := []struct {
		name string
		push []signal.Signal
		want []signal.Signal
	}{
		{
			name: "same target delivers once with the latest revision",
			push: []signal.Signal{
				{Kind: "decorations.changed", Space: "s1", Target: "f1", Revision: 1},
				{Kind: "decorations.changed", Space: "s1", Target: "f1", Revision: 2},
				{Kind: "decorations.changed", Space: "s1", Target: "f1", Revision: 3},
			},
			want: []signal.Signal{{Kind: "decorations.changed", Space: "s1", Target: "f1", Revision: 3}},
		},
		{
			name: "distinct targets stay independent in arrival order",
			push: []signal.Signal{
				{Kind: "fs.changed", Space: "s1", Target: "/a"},
				{Kind: "fs.changed", Space: "s1", Target: "/b"},
				{Kind: "fs.changed", Space: "s1", Target: "/a"},
			},
			want: []signal.Signal{
				{Kind: "fs.changed", Space: "s1", Target: "/a"},
				{Kind: "fs.changed", Space: "s1", Target: "/b"},
			},
		},
		{
			name: "kind and space are part of the target",
			push: []signal.Signal{
				{Kind: "fs.changed", Space: "s1", Target: "/a"},
				{Kind: "slot.changed", Space: "s1", Target: "/a", Revision: 4},
				{Kind: "fs.changed", Space: "s2", Target: "/a"},
			},
			want: []signal.Signal{
				{Kind: "fs.changed", Space: "s1", Target: "/a"},
				{Kind: "slot.changed", Space: "s1", Target: "/a", Revision: 4},
				{Kind: "fs.changed", Space: "s2", Target: "/a"},
			},
		},
		{
			name: "every fs.changed with a payload names another change and is kept in order",
			push: []signal.Signal{
				{Kind: "fs.changed", Target: "t1", Revision: 1, Payload: []byte(`{"path":"a"}`)},
				{Kind: "fs.changed", Target: "t1", Revision: 2},
				{Kind: "fs.changed", Target: "t1", Revision: 3, Payload: []byte(`{"path":"b"}`)},
				{Kind: "fs.changed", Target: "t1", Revision: 4},
				{Kind: "fs.changed", Target: "t1", Revision: 5, Payload: []byte(`{"path":"a"}`)},
			},
			want: []signal.Signal{
				{Kind: "fs.changed", Target: "t1", Revision: 1, Payload: []byte(`{"path":"a"}`)},
				{Kind: "fs.changed", Target: "t1", Revision: 4},
				{Kind: "fs.changed", Target: "t1", Revision: 3, Payload: []byte(`{"path":"b"}`)},
				{Kind: "fs.changed", Target: "t1", Revision: 5, Payload: []byte(`{"path":"a"}`)},
			},
		},
		{
			name: "another kind with a payload still delivers only the latest",
			push: []signal.Signal{
				{Kind: "decorations.changed", Target: "s1", Revision: 1, Payload: []byte(`{"a":1}`)},
				{Kind: "decorations.changed", Target: "s1", Revision: 2, Payload: []byte(`{"a":2}`)},
			},
			want: []signal.Signal{{Kind: "decorations.changed", Target: "s1", Revision: 2, Payload: []byte(`{"a":2}`)}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertCoalesced(t, tt.push, tt.want)
		})
	}
}

func TestQueueRequeuesAfterDelivery(t *testing.T) {
	q := signal.NewQueue(signal.NewGauge())
	first := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a", Revision: 1}
	second := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a", Revision: 2}

	q.Push(first)
	require.Equal(t, []signal.Signal{first}, drain(t, q, 1))
	q.Push(second)
	require.Equal(t, []signal.Signal{second}, drain(t, q, 1))
}

func TestNextWaitsForPush(t *testing.T) {
	q := signal.NewQueue(signal.NewGauge())
	want := signal.Signal{Kind: "timer", Space: "s1", Target: "t"}
	got := make(chan signal.Signal, 1)
	go func() {
		s, err := q.Next(context.Background())
		if err == nil {
			got <- s
		}
	}()
	q.Push(want)
	require.Equal(t, want, <-got)
}

func TestSignalsAreNeverStored(t *testing.T) {
	pkg, err := build.ImportDir(".", 0)
	require.NoError(t, err)
	for _, imp := range pkg.Imports {
		require.NotContains(t, strings.Split(imp, "/"), "adapter", imp)
	}
}

func TestClosedQueueDiscardsSignals(t *testing.T) {
	queued := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a"}
	later := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/b"}
	tests := []struct {
		name  string
		close func(q *signal.Queue)
	}{
		{name: "closed once", close: func(q *signal.Queue) { q.Close() }},
		{name: "closed twice", close: func(q *signal.Queue) { q.Close(); q.Close() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := signal.NewQueue(signal.NewGauge())
			q.Push(queued)

			tt.close(q)
			q.Push(later)

			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, err := q.Next(ctx)
			require.ErrorIs(t, err, context.Canceled)
		})
	}
}
