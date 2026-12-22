package relocate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestMCPLeftoversSweep(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		wantKept bool
	}{
		{name: "the descriptor's mcp config is deleted", file: "mcp.json"},
		{name: "a file no descriptor names is kept", file: "settings.json", wantKept: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.wantKept, survivesSweep(t, tc.file))
		})
	}
}

func leftoverFile(
	t *testing.T,
	home string,
	name string,
) string {
	t.Helper()
	path := filepath.Join(paths.RunnerDir(home, "t1", "r1", "claude"), name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("secret"), 0o600))
	return path
}

func survivesSweep(
	t *testing.T,
	name string,
) bool {
	t.Helper()
	home := t.TempDir()
	path := leftoverFile(t, home, name)
	sweeper := mcpLeftovers{
		registry: descriptor.New(home),
		accept:   func([]byte) bool { return true },
		home:     home,
	}
	require.NoError(t, sweeper.Sweep(t.Context()))
	_, err := os.Stat(path)
	return err == nil
}
