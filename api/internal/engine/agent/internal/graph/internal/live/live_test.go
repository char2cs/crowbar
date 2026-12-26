package live_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type untouched struct{}

func (untouched) Touch(
	context.Context,
	string,
) {
}

func TestLiveStages_TheRunnerTableIndexesRunnersByIDAndThread(t *testing.T) {
	table := live.NewLive(untouched{}).Table
	require.NoError(t, table.Add(model.Runner{ID: "r1", ProviderID: "claude", CurrentChatID: "t1"}))

	byID, foundID := table.ByRunner("r1")
	byThread, foundThread := table.ByThread("t1")
	_, foundOther := table.ByThread("t2")

	assert.True(t, foundID)
	assert.True(t, foundThread)
	assert.False(t, foundOther)
	assert.Equal(t, byID, byThread)
}
