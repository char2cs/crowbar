package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptSubmitter_SubmitAndDeliverNeedALiveRunner(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	submitter := agent.NewPromptSubmitter(w.agent)

	require.Error(t, submitter.Submit(t.Context(), "t1", "hi", promptRequestID))
	require.Error(t, submitter.Deliver(t.Context(), "t1", "hi"))
}

func TestPromptSubmitter_SubmitReachesTheRunnersTerminal(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: permission.PermissionLevels()[2],
	}))

	err := agent.NewPromptSubmitter(w.agent).Submit(t.Context(), "t1", "ship it", promptRequestID)

	require.NoError(t, err)
	assert.Contains(t, w.terminal.wrote("s1"), "ship it")
}
