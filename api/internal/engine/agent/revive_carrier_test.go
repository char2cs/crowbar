package agent_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestReviveLauncher_ADormantThreadRevivesItsLastProvider(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	record := threadrecord.Record{ID: "t1", ProviderID: claude}

	providerID, launch, err := agent.StagesOf(w.agent).Revive.Target(t.Context(), record, "")

	require.NoError(t, err)
	assert.True(t, launch)
	assert.Equal(t, claude, providerID)
}

func TestReviveLauncher_ALiveThreadWithNoStagedProviderLaunchesNothing(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(session.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))

	_, launch, err := stages.Revive.Target(t.Context(), threadrecord.Record{ID: "t1", ProviderID: claude}, "")

	require.NoError(t, err)
	assert.False(t, launch)
}

func TestReviveLauncher_LaunchingADormantThreadSpawnsItsProviderWithTheChosenSelection(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	record, err := stages.Records.Get(t.Context(), "t1")
	require.NoError(t, err)
	hold, ctx, err := stages.Live.Holds.Acquire(t.Context(), "t1")
	require.NoError(t, err)
	defer hold.Release()

	submission, err := stages.Revive.Launch(ctx, hold, record, claude, lifecycle.ReviveRequest{
		RequestID: promptRequestID, Text: "carry on", Selection: &selection.Selection{Model: "sonnet", Effort: "high"},
	})

	require.NoError(t, err)
	assert.Equal(t, "session-1", submission.TerminalSessionID)
	require.Len(t, w.terminal.created, 1)
	argv := strings.Join(w.terminal.created[0], " ")
	assert.Contains(t, argv, "sonnet")
	assert.Contains(t, argv, "high")
}
