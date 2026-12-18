package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestResumeSessionChangeIgnoresNonMarkerRows(t *testing.T) {
	h := newSessionHarness(t, ledger.MarkerSessionConflict)
	turn, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: "r1"})
	require.NoError(t, err)
	h.announcer.Rows = append([]ledger.Row{turn}, h.announcer.Rows...)
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, model.CanonicalEvent{SessionID: "s1"}))
	require.Equal(t, []string{"r1/" + model.AgentExitDisplaced}, h.ender.Ended)
}
