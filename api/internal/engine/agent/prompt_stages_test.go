package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const promptRequestID = "6f1c2f6e-3f0a-4c3e-8d0b-1a2b3c4d5e6f"

func TestPromptStages_PromptSentRightAfterConstructionReachesTheTerminal(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: permission.PermissionLevels()[2],
	}))

	_, err := stages.Prompt.Send(t.Context(), "t1", "second", promptRequestID)

	require.NoError(t, err)
	assert.Contains(t, w.terminal.wrote("s1"), "second")
}

func TestPromptStages_WithoutALiveRunnerThePromptIsRefused(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := agent.StagesOf(w.agent).Prompt.Send(t.Context(), "t1", "second", promptRequestID)

	require.Error(t, err)
}
