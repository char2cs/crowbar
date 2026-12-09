package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestResumeSessionChangeIgnoresNonMarkerRows(t *testing.T) {
	h := newSessionHarness(t, ledger.MarkerSessionConflict)
	turn, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: "r1"})
	require.NoError(t, err)
	h.announcer.rows = append([]ledger.Row{turn}, h.announcer.rows...)
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, model.CanonicalEvent{SessionID: "s1"}))
	require.Equal(t, []string{"r1/" + domain.AgentExitDisplaced}, h.ender.ended)
}
