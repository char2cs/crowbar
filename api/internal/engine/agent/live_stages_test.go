package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestLiveStages_TheRunnerTableIndexesRunnersByIDAndThread(t *testing.T) {
	w := newWorld(t)
	table := agent.StagesOf(w.agent).Live.Table
	require.NoError(t, table.Add(session.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))

	byID, foundID := table.ByRunner("r1")
	byThread, foundThread := table.ByThread("t1")
	_, foundOther := table.ByThread("t2")

	assert.True(t, foundID)
	assert.True(t, foundThread)
	assert.False(t, foundOther)
	assert.Equal(t, byID, byThread)
}
