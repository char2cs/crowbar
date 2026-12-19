package intent_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
)

func TestIntentKeeper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, clock := spy.Seeded(t)
	keeper := intent.NewIntentKeeper(ops, clock)
	want := spy.ConfirmedDelete()

	require.NoError(t, keeper.Store(ctx, spy.RunningID, want))
	require.NoError(t, keeper.SaveState(ctx, spy.RunningID, json.RawMessage(`{"checked":true}`)))
	loaded, err := keeper.Load(ctx, spy.RunningID)
	require.NoError(t, err)
	state, err := keeper.State(ctx, spy.RunningID)
	require.NoError(t, err)
	key, err := keeper.BeginAttempt(ctx, spy.LapsedID)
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
	assert.Equal(t, spy.LapsedID+"/attempt-2", key.String())
	assert.Len(t, byThread, 4)
	assert.Len(t, unfinished, 4)
	require.NotNil(t, holder)
	assert.Equal(t, spy.RunningID, holder.ID)
	assert.Equal(t, []fact.Subject{{Space: spy.TestSpace, Folder: "folder-a"}}, hidden)
}
