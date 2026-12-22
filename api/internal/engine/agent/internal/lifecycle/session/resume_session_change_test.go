package session_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/require"
)

func TestResumeSessionChangeIgnoresNonMarkerRows(t *testing.T) {
	h := newSessionHarness(t, modelsession.MarkerSessionConflict)
	turn, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", modelrunner.Started{RunnerID: "r1"})
	require.NoError(t, err)
	h.announcer.Rows = append([]ledger.Row{turn}, h.announcer.Rows...)
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, canonical.Event{SessionID: "s1"}))
	require.Equal(t, []string{"r1/" + model.AgentExitDisplaced}, h.ender.Ended)
}
