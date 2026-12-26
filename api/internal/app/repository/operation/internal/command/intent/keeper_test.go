package intent_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

func TestIntentKeeper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, clock := Seeded(t)
	keeper := intent.New(ops, clock)
	want := ConfirmedDelete()

	require.NoError(t, keeper.Store(ctx, RunningID, want))
	require.NoError(t, keeper.SaveState(ctx, RunningID, json.RawMessage(`{"checked":true}`)))
	loaded, err := keeper.Load(ctx, RunningID)
	require.NoError(t, err)
	state, err := keeper.State(ctx, RunningID)
	require.NoError(t, err)
	key, err := keeper.BeginAttempt(ctx, LapsedID)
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
	assert.Equal(t, LapsedID+"/attempt-2", key.String())
	assert.Len(t, byThread, 4)
	assert.Len(t, unfinished, 4)
	require.NotNil(t, holder)
	assert.Equal(t, RunningID, holder.ID)
	assert.Equal(t, []fact.Subject{{Space: TestSpace, Folder: "folder-a"}}, hidden)
}
