package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestSpawnLauncherRun(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{})
	require.NoError(t, err)
	assembled, err := h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	runnerID, err := h.launcher.Run(context.Background(), prepared, assembled)
	require.NoError(t, err)
	require.Equal(t, "r1", runnerID)
	require.Contains(t, h.store.kinds(), transcript.LedgerKindRunnerStarted)
}

func TestSpawnLauncherRunTerminalFailure(t *testing.T) {
	h := newSpawnHarness(t)
	h.terminal.createErr = errors.New("x")
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{})
	require.NoError(t, err)
	assembled, err := h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	_, err = h.launcher.Run(context.Background(), prepared, assembled)
	require.Error(t, err)
	require.NotEmpty(t, h.dirs.reaped)
}
