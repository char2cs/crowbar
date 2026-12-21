package record_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelproblem "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/spawnrunfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
)

func TestRefusedInStartup(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	h.Exits.Reason = model.AgentExitResumeFailed
	require.NoError(t, h.Live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	require.True(t, h.Live.ExitBeforeStart("r1"))
	runner := model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
	err := h.Recorder.Record(context.Background(), runner, "", nil)
	require.ErrorIs(t, err, spawnport.ErrProviderExitedDuringStartup)
	require.ErrorIs(t, err, spawnport.ErrSpawnSessionRefused)
	require.NotErrorIs(t, err, spawnport.ErrSpawnPromptUndeliverable)
	require.Equal(t, modelproblem.SessionLost, problem.Of(err).Code)
}
