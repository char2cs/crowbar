package record_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/spawnrunfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
)

func TestSpawnRecorderRecord(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	runner := model.Runner{
		ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1", LaunchModel: "gpt",
	}
	require.NoError(t, h.Live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	staged := &selection.Selection{Model: "other", Effort: "low"}
	require.NoError(t, h.Recorder.Record(context.Background(), runner, "sess", staged))
	require.Contains(t, h.Store.Kinds(), ledger.KindRunnerStarted)
	require.Equal(t, int32(1), h.Wake.Woken.Load())
	require.Equal(t, []string{"t1/other/low"}, h.Carried.Committed)
	view, ok := h.Live.View("t1")
	require.True(t, ok)
	require.True(t, view.Started)
}

func TestSpawnRecorderRecordSkipsACommitTheRecordAlreadyHolds(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	require.NoError(t, h.Live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	runner := model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}
	require.NoError(t, h.Recorder.Record(context.Background(), runner, "", &selection.Selection{Model: "gpt"}))
	require.Empty(t, h.Carried.Committed)
}

func TestSpawnRecorderRecordSurfacesAnEarlyExit(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	h.Exits.Reason = model.AgentExitConnectionLost
	require.NoError(t, h.Live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	require.True(t, h.Live.ExitBeforeStart("r1"))
	runner := model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
	err := h.Recorder.Record(context.Background(), runner, "", nil)
	require.ErrorIs(t, err, spawnport.ErrProviderExitedDuringStartup)
	require.NotErrorIs(t, err, spawnport.ErrSpawnSessionRefused)
}

func TestSpawnRecorderRecordMarksOnlyARealProviderSwitch(t *testing.T) {
	tests := []struct {
		name       string
		ApplyErr   error
		wantMarker bool
	}{
		{"a changed provider", nil, true},
		{"the provider the thread already has", fmt.Errorf("set provider: unchanged: %w", asynxModels.ErrValidation), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := spawnrunfix.NewSpawnHarness(t)
			h.Records.Err = tc.ApplyErr
			require.NoError(t, h.Live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
			runner := model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
			require.NoError(t, h.Recorder.Record(context.Background(), runner, "", nil))
			require.Equal(t, tc.wantMarker, slices.Contains(h.Store.Kinds(), ledger.KindMarker))
		})
	}
}

func TestSpawnRecorderRecordSortsAFailureFromBeforeTheSwitchBeforeItsMarker(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	failed, err := ledger.NewRow(ledger.KindTurnFailed, "", "",
		session.TurnFailed{Reason: "model_not_found"})
	require.NoError(t, err)
	_, _, err = h.Store.Append(context.Background(), "t1", failed)
	require.NoError(t, err)
	require.NoError(t, h.Live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	runner := model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
	require.NoError(t, h.Recorder.Record(context.Background(), runner, "", nil))
	seqs := map[ledger.Kind]int64{}
	for _, row := range h.Store.Rows {
		seqs[row.Kind] = row.Seq
	}
	require.Less(t, seqs[ledger.KindTurnFailed], seqs[ledger.KindMarker])
}
