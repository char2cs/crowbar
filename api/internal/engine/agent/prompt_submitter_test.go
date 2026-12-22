package agent_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptSubmitter_SubmitNeedsALiveRunner(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.Error(t, agent.NewPromptSubmitter(w.agent).Submit(t.Context(), "t1", "hi", promptRequestID))
}

func TestPromptSubmitter_SubmitReachesTheRunnersTerminal(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: permission.Levels()[2],
	}))

	err := agent.NewPromptSubmitter(w.agent).Submit(t.Context(), "t1", "ship it", promptRequestID)

	require.NoError(t, err)
	assert.Contains(t, w.terminal.wrote("s1"), "ship it")
}

func TestPromptSubmitter_DeliverLaunchesARunnerForANewThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	started, err := w.agent.Threads().Start(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "ready", started.State)
	runner, live := agent.StagesOf(w.agent).Live.Table.ByThread("t1")
	require.True(t, live)
	assert.Equal(t, claude, runner.ProviderID)
	require.Len(t, w.terminal.created, 1)
	assert.Contains(t, strings.Join(w.terminal.created[0], " "), "hello")
}
