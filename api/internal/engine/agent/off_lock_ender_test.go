package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestOffLockEnder_EndsALiveRunnerInTheBackground(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	runner := model.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}
	require.NoError(t, stages.Live.Table.Add(runner))

	agent.NewOffLockEnder(w.agent).EndOffLock(t.Context(), runner, model.AgentExitDisplaced)
	stages.Live.Background.Stop()

	_, live := stages.Live.Table.ByRunner("r1")
	assert.False(t, live)
}
