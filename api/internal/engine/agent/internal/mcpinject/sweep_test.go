package mcpinject

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths"
)

func TestSweepLeftovers(t *testing.T) {
	home := t.TempDir()
	stale := []string{
		filepath.Join(paths.RunnerDir(home, "t1", "r1", "claude"), "mcp.json"),
		filepath.Join(paths.RunnerDir(home, "t2", "r2", "claude"), "mcp.json"),
	}
	kept := filepath.Join(paths.RunnerDir(home, "t1", "r1", "claude"), "settings.json")
	for _, path := range append(stale, kept) {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	}

	require.NoError(t, SweepLeftovers(home, "mcp.json"))
	for _, path := range stale {
		require.NoFileExists(t, path)
	}
	require.FileExists(t, kept)
	require.NoError(t, SweepLeftovers(t.TempDir(), "mcp.json"))
}
