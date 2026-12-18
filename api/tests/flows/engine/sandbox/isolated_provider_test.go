package sandbox_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"

	"github.com/stretchr/testify/require"
)

func sourceScript(
	t *testing.T,
) string {
	t.Helper()
	source := filepath.Join(t.TempDir(), "claude-echo.yaml")
	require.NoError(t, os.WriteFile(source, []byte("steps: []\n"), 0o600))
	return source
}

func TestIsolateProvider(t *testing.T) {
	parent := t.TempDir()
	isolated, err := sandbox.IsolateProvider(parent, sourceScript(t))
	require.NoError(t, err)
	require.Equal(t, filepath.Join(parent, "provider", "claude-echo.yaml"), isolated.Script)
	require.Equal(t, filepath.Join(parent, "provider", "claude-home"), isolated.ClaudeConfig)
	copied, err := os.ReadFile(isolated.Script)
	require.NoError(t, err)
	require.Equal(t, "steps: []\n", string(copied))
	require.DirExists(t, isolated.ClaudeConfig)
}

func TestIsolateProviderRefuses(t *testing.T) {
	source := sourceScript(t)
	blocker := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	tests := []struct {
		name   string
		parent string
		script string
	}{
		{name: "a missing script", parent: t.TempDir(), script: source + ".gone"},
		{name: "a parent that is a file", parent: blocker, script: source},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sandbox.IsolateProvider(tc.parent, tc.script)
			require.Error(t, err)
		})
	}
}
