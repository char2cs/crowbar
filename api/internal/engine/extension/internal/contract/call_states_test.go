package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
)

var (
	_ keyed.WritesSource        = (*contract.CallStates)(nil)
	_ contract.OperationsCall   = (*contract.CallStates)(nil)
	_ contract.FoldersCall      = (*contract.CallStates)(nil)
	_ contract.FoldersCreations = (*contract.CallStates)(nil)
	_ contract.ThreadsCreations = (*contract.CallStates)(nil)
)

func TestCallStatesWithoutACallAreInert(t *testing.T) {
	ctx := context.Background()
	states := contract.NewCallStates()

	states.RecordThread(ctx, "t-1")
	states.RecordFolder(ctx, "wt:/a")
	states.RecordOperation(ctx, "op-1")

	require.False(t, states.CreatedThread(ctx, "t-1"))
	require.False(t, states.CreatedFolder(ctx, "wt:/a"))
	require.False(t, states.InPrepare(ctx))
	require.Empty(t, states.OpenOperation(ctx))
	require.Zero(t, states.NextOrdinal(ctx))
}

func TestCallStatesWithoutACallRunUnkeyedWrites(t *testing.T) {
	ctx := context.Background()
	states := contract.NewCallStates()
	ran := 0

	for range 2 {
		_, err := states.Writes(ctx).Create(ctx, "threads.create", nil, func(context.Context) (
			[]byte,
			error,
		) {
			ran++
			return nil, nil
		})
		require.NoError(t, err)
	}

	require.Equal(t, 2, ran)
}
