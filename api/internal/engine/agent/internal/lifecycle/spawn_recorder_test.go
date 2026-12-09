package lifecycle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestSpawnRecorderRecord(t *testing.T) {
	h := newSpawnHarness(t)
	runner := model.Runner{
		ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1", LaunchModel: "gpt",
	}
	require.NoError(t, h.live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	staged := &model.Selection{Model: "other", Effort: "low"}
	require.NoError(t, h.recorder.Record(context.Background(), runner, "sess", staged))
	require.Contains(t, h.store.kinds(), transcript.LedgerKindRunnerStarted)
	require.Equal(t, int32(1), h.wake.woken.Load())
	require.Equal(t, []string{"t1/other/low"}, h.carried.committed)
	view, ok := h.live.View("t1")
	require.True(t, ok)
	require.True(t, view.Started)
}

func TestSpawnRecorderRecordSkipsACommitTheRecordAlreadyHolds(t *testing.T) {
	h := newSpawnHarness(t)
	require.NoError(t, h.live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	runner := model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}
	require.NoError(t, h.recorder.Record(context.Background(), runner, "", &model.Selection{Model: "gpt"}))
	require.Empty(t, h.carried.committed)
}

func TestSpawnRecorderRecordSurfacesAnEarlyExit(t *testing.T) {
	h := newSpawnHarness(t)
	h.exits.reason = model.AgentExitConnectionLost
	require.NoError(t, h.live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	require.True(t, h.live.ExitBeforeStart("r1"))
	runner := model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
	err := h.recorder.Record(context.Background(), runner, "", nil)
	require.ErrorIs(t, err, lifecycle.ErrProviderExitedDuringStartup)
	require.NotErrorIs(t, err, lifecycle.ErrSpawnSessionRefused)
}
