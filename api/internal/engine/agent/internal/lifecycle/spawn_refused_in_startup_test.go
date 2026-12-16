package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestRefusedInStartup(t *testing.T) {
	h := newSpawnHarness(t)
	h.exits.reason = model.AgentExitResumeFailed
	require.NoError(t, h.live.Add(model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1"}))
	require.True(t, h.live.ExitBeforeStart("r1"))
	runner := model.Runner{ID: "r1", ProviderID: "codex", CurrentChatID: "t1", TerminalSession: "s1"}
	err := h.recorder.Record(context.Background(), runner, "", nil)
	require.ErrorIs(t, err, lifecycle.ErrProviderExitedDuringStartup)
	require.ErrorIs(t, err, lifecycle.ErrSpawnSessionRefused)
	require.NotErrorIs(t, err, lifecycle.ErrSpawnPromptUndeliverable)
	require.Equal(t, model.ProblemSessionLost, problem.Of(err).Code)
}
