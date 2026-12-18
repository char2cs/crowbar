package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestRunnerStages_ExitingARunnerRemovesItFromTheTable(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(session.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))

	stages.Exits.EndUnheld(t.Context(), "r1")

	_, live := stages.Live.Table.ByRunner("r1")
	assert.False(t, live)
}
