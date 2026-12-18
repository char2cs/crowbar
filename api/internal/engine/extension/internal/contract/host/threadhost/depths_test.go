package threadhost_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
)

var _ threadport.Chain = (*threadhost.Depths)(nil)

type carried struct {
	thread domain.ThreadID
	depth  int
}

func carryAll(
	depths *threadhost.Depths,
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
		ask   domain.ThreadID
		want  int
	}{
		{name: "an unknown thread is at the root", ask: "t-1", want: 0},
		{name: "a carried depth is returned", carry: []carried{{"t-1", 2}}, ask: "t-1", want: 2},
		{name: "another thread is unaffected", carry: []carried{{"t-1", 2}}, ask: "t-2", want: 0},
		{name: "a later carry replaces the depth", carry: []carried{{"t-1", 1}, {"t-1", 3}}, ask: "t-1", want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			depths := threadhost.NewThreadDepths()
			carryAll(depths, tt.carry)

			require.Equal(t, tt.want, depths.Depth(context.Background(), tt.ask))
		})
	}
}

func TestThreadDepthsForgetTheOldestWhenFull(t *testing.T) {
	const capacity = 4096
	depths := threadhost.NewThreadDepths()
	ctx := context.Background()

	for i := range capacity + 1 {
		depths.Carry(ctx, domain.ThreadID(fmt.Sprintf("t-%d", i)), 1)
	}

	require.Zero(t, depths.Depth(ctx, "t-0"))
	require.Equal(t, 1, depths.Depth(ctx, "t-1"))
	require.Equal(t, 1, depths.Depth(ctx, domain.ThreadID(fmt.Sprintf("t-%d", capacity))))
}
