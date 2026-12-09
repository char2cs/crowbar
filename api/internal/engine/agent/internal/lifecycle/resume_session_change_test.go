package lifecycle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestResumeSessionChangeIgnoresNonMarkerRows(t *testing.T) {
	h := newSessionHarness(t, transcript.LedgerMarkerSessionConflict)
	turn, err := transcript.LedgerNewRow(transcript.LedgerKindRunnerStarted, "", "", transcript.AliasLedgerRunnerStarted{RunnerID: "r1"})
	require.NoError(t, err)
	h.announcer.rows = append([]transcript.AliasLedgerRow{turn}, h.announcer.rows...)
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, model.CanonicalEvent{SessionID: "s1"}))
	require.Equal(t, []string{"r1/" + model.AgentExitDisplaced}, h.ender.ended)
}
