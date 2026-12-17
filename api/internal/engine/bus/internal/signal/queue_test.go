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
	q := signal.NewQueue()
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertCoalesced(t, tt.push, tt.want)
		})
	}
}

func TestQueueRequeuesAfterDelivery(t *testing.T) {
	q := signal.NewQueue()
	first := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a", Revision: 1}
	second := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a", Revision: 2}

	q.Push(first)
	require.Equal(t, []signal.Signal{first}, drain(t, q, 1))
	q.Push(second)
	require.Equal(t, []signal.Signal{second}, drain(t, q, 1))
}

func TestNextWaitsForPush(t *testing.T) {
	q := signal.NewQueue()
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

func TestPushReportsWhetherItEnqueued(t *testing.T) {
	q := signal.NewQueue()
	a := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a"}
	b := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/b"}

	require.True(t, q.Push(a))
	require.False(t, q.Push(a))
	require.True(t, q.Push(b))
	require.Equal(t, 2, q.Close())
	require.False(t, q.Push(a))
	require.Zero(t, q.Close())
}
