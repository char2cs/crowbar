package spawnrun_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/spawnrunfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
)

func TestSpawnLauncherRun(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", launch.SpawnInput{})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	runnerID, err := h.Launcher.Run(context.Background(), prepared, assembled)
	require.NoError(t, err)
	require.Equal(t, "r1", runnerID)
	require.Contains(t, h.Store.Kinds(), ledger.KindRunnerStarted)
}

func TestSpawnLauncherRunTerminalFailure(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	h.Terminal.CreateErr = errors.New("x")
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", launch.SpawnInput{})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	_, err = h.Launcher.Run(context.Background(), prepared, assembled)
	require.Error(t, err)
	require.NotEmpty(t, h.Dirs.Reaped)
}
