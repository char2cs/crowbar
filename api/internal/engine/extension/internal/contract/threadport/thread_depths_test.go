package threadport_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
)

var _ threadport.ThreadsChain = (*threadport.ThreadDepths)(nil)

type carried struct {
	thread thread.ID
	depth  int
}

func carryAll(
	depths *threadport.ThreadDepths,
	items []carried,
) {
	for _, item := range items {
		depths.Carry(context.Background(), item.thread, item.depth)
	}
}

func TestThreadDepths(t *testing.T) {
	tests := []struct {
		name  string
		carry []carried
		ask   thread.ID
		want  int
	}{
		{name: "an unknown thread is at the root", ask: "t-1", want: 0},
		{name: "a carried depth is returned", carry: []carried{{"t-1", 2}}, ask: "t-1", want: 2},
		{name: "another thread is unaffected", carry: []carried{{"t-1", 2}}, ask: "t-2", want: 0},
		{name: "a later carry replaces the depth", carry: []carried{{"t-1", 1}, {"t-1", 3}}, ask: "t-1", want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			depths := threadport.NewThreadDepths()
			carryAll(depths, tt.carry)

			require.Equal(t, tt.want, depths.Depth(context.Background(), tt.ask))
		})
	}
}

func TestThreadDepthsForgetTheOldestWhenFull(t *testing.T) {
	const capacity = 4096
	depths := threadport.NewThreadDepths()
	ctx := context.Background()

	for i := range capacity + 1 {
		depths.Carry(ctx, thread.ID(fmt.Sprintf("t-%d", i)), 1)
	}

	require.Zero(t, depths.Depth(ctx, "t-0"))
	require.Equal(t, 1, depths.Depth(ctx, "t-1"))
	require.Equal(t, 1, depths.Depth(ctx, thread.ID(fmt.Sprintf("t-%d", capacity))))
}
