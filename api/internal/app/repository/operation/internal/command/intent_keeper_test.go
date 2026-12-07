package command

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntentKeeper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, clock := seeded(t)
	keeper := NewIntentKeeper(ops, clock)
	want := confirmedDelete()

	require.NoError(t, keeper.Store(ctx, runningID, want))
	require.NoError(t, keeper.SaveState(ctx, runningID, json.RawMessage(`{"checked":true}`)))
	loaded, err := keeper.Load(ctx, runningID)
	require.NoError(t, err)
	state, err := keeper.State(ctx, runningID)
	require.NoError(t, err)
	key, err := keeper.BeginAttempt(ctx, lapsedID)
	require.NoError(t, err)
	byThread, err := keeper.OpenByThread(ctx, "thread-1")
	require.NoError(t, err)
	unfinished, err := keeper.Unfinished(ctx)
	require.NoError(t, err)
	holder, err := keeper.HoldingFolder(ctx, "folder-a")
	require.NoError(t, err)
	hidden, err := keeper.HiddenTargets(ctx)
	require.NoError(t, err)

	assert.Equal(t, want, loaded)
	assert.JSONEq(t, `{"checked":true}`, string(state))
	assert.Equal(t, lapsedID+"/attempt-2", key.String())
	assert.Len(t, byThread, 4)
	assert.Len(t, unfinished, 4)
	require.NotNil(t, holder)
	assert.Equal(t, runningID, holder.ID)
	assert.Equal(t, []Subject{{Space: testSpace, Folder: "folder-a"}}, hidden)
}
