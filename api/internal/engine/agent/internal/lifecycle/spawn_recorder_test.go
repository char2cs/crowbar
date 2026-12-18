package lifecycle_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/stretchr/testify/require"
)

func TestSpawnRecorderRecord(t *testing.T) {
	h := newSpawnHarness(t)
	runner := session.Runner{
		ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1", LaunchModel: "gpt",
	}
	require.NoError(t, h.live.Add(session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	staged := &selection.Selection{Model: "other", Effort: "low"}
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
	require.NoError(t, h.live.Add(session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	runner := session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}
	require.NoError(t, h.recorder.Record(context.Background(), runner, "", &selection.Selection{Model: "gpt"}))
	require.Empty(t, h.carried.committed)
}

func TestSpawnRecorderRecordSurfacesAnEarlyExit(t *testing.T) {
	h := newSpawnHarness(t)
	h.exits.reason = exit.ConnectionLost
	require.NoError(t, h.live.Add(session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	require.True(t, h.live.ExitBeforeStart("r1"))
	runner := session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
	err := h.recorder.Record(context.Background(), runner, "", nil)
	require.ErrorIs(t, err, lifecycle.ErrProviderExitedDuringStartup)
	require.NotErrorIs(t, err, lifecycle.ErrSpawnSessionRefused)
}

func TestSpawnRecorderRecordMarksOnlyARealProviderSwitch(t *testing.T) {
	tests := []struct {
		name       string
		applyErr   error
		wantMarker bool
	}{
		{"a changed provider", nil, true},
		{"the provider the thread already has", fmt.Errorf("set provider: unchanged: %w", asynxModels.ErrValidation), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newSpawnHarness(t)
			h.records.err = tc.applyErr
			require.NoError(t, h.live.Add(session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
			runner := session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
			require.NoError(t, h.recorder.Record(context.Background(), runner, "", nil))
			require.Equal(t, tc.wantMarker, slices.Contains(h.store.kinds(), transcript.LedgerKindMarker))
		})
	}
}

func TestSpawnRecorderRecordSortsAFailureFromBeforeTheSwitchBeforeItsMarker(t *testing.T) {
	h := newSpawnHarness(t)
	failed, err := transcript.LedgerNewRow(transcript.LedgerKindTurnFailed, "", "",
		ledger.TurnFailed{Reason: "model_not_found"})
	require.NoError(t, err)
	_, _, err = h.store.Append(context.Background(), "t1", failed)
	require.NoError(t, err)
	require.NoError(t, h.live.Add(session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	runner := session.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
	require.NoError(t, h.recorder.Record(context.Background(), runner, "", nil))
	seqs := map[transcript.AliasLedgerKind]int64{}
	for _, row := range h.store.rows {
		seqs[row.Kind] = row.Seq
	}
	require.Less(t, seqs[transcript.LedgerKindTurnFailed], seqs[transcript.LedgerKindMarker])
}
