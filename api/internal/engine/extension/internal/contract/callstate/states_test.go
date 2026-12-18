package callstate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
)

var (
	_ threadport.WritesSource = (*callstate.States)(nil)
	_ operationhost.Call      = (*callstate.States)(nil)
	_ folderport.Call         = (*callstate.States)(nil)
	_ folderport.Creations    = (*callstate.States)(nil)
	_ threadport.Creations    = (*callstate.States)(nil)
)

func TestCallStatesWithoutACallAreInert(t *testing.T) {
	ctx := context.Background()
	states := callstate.NewStates()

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
	states := callstate.NewStates()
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
