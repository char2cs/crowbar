package callstate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
)

func TestCallStatesWithoutACallAreInert(t *testing.T) {
	ctx := context.Background()
	states := callstate.NewCallStates()

	states.ThreadCreations.RecordThread(ctx, "t-1")
	states.Creations.RecordFolder(ctx, "wt:/a")
	states.Operation.RecordOperation(ctx, "op-1")

	require.False(t, states.Creations.CreatedThread(ctx, "t-1"))
	require.False(t, states.Creations.CreatedFolder(ctx, "wt:/a"))
	require.False(t, states.Call.InPrepare(ctx))
	require.Empty(t, states.Call.OpenOperation(ctx))
	require.Zero(t, states.Ordinals.NextOrdinal(ctx))
}

func TestCallStatesWithoutACallRunUnkeyedWrites(t *testing.T) {
	ctx := context.Background()
	states := callstate.NewCallStates()
	ran := 0

	for range 2 {
		_, err := states.Call.Writes(ctx).Create(ctx, "threads.create", nil, func(context.Context) (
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
