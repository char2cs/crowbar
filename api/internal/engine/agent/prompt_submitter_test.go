package agent_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/domain/setting"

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
		LaunchPermissionLevel: setting.PermissionLevels()[2],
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

func TestPromptSubmitter_DeliverToACLIThatExitsDuringStartupLosesTheSession(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Threads().Start(t.Context(), "t1")
	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	conversation, assigned := state.Conversation(claude)
	require.True(t, assigned)
	turned, err := modelledger.NewRow(modelledger.KindTurnStarted, "", "turn-1", session.TurnStarted{
		Provider: claude, SessionID: conversation.SessionID,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", turned)
	require.NoError(t, err)
	w.terminal.exits["session-1"](0, "")
	w.terminal.refusal = "No conversation found with session ID: " + conversation.SessionID

	err = agent.NewPromptSubmitter(w.agent).Deliver(t.Context(), "t1", "carry on")

	require.ErrorIs(t, err, agent.ErrSessionLost)
	require.Len(t, w.terminal.created, 2)
	assert.Contains(t, w.terminal.created[1], "--resume")
}
