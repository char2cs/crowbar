package safemode_test

import (
	"os"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/safemode"
)

func resetCrashOutput(
	t *testing.T,
) {
	t.Helper()
	t.Cleanup(func() {
		require.NoError(t, debug.SetCrashOutput(nil, debug.CrashOptions{}))
	})
}

func TestStartCrashOutputRotatesEachStart(t *testing.T) {
	resetCrashOutput(t)
	root := openRoot(t)
	require.NoError(t, root.WriteFile(safemode.CrashOutputFile, []byte("previous trace"), 0o600))

	require.NoError(t, safemode.StartCrashOutput(root))

	previous, err := root.ReadFile(safemode.CrashOutputFile + ".prev")
	require.NoError(t, err)
	require.Equal(t, "previous trace", string(previous))
	current, err := root.ReadFile(safemode.CrashOutputFile)
	require.NoError(t, err)
	require.Empty(t, current)
}

func TestStartCrashOutputFirstStart(t *testing.T) {
	resetCrashOutput(t)
	root := openRoot(t)

	require.NoError(t, safemode.StartCrashOutput(root))

	_, err := root.Stat(safemode.CrashOutputFile)
	require.NoError(t, err)
	_, err = root.Stat(safemode.CrashOutputFile + ".prev")
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestStartCrashOutputFailsOnClosedRoot(t *testing.T) {
	require.Error(t, safemode.StartCrashOutput(closedRoot(t)))
}
