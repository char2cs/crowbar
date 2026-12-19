package runner_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/runner"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

func TestFindRunner(t *testing.T) {
	home := t.TempDir()
	segment := filepath.Join(home, "projects", "p", "runners", "seg-1-claude")
	other := filepath.Join(home, "projects", "p", "runners", "seg-10-claude")
	for dir, token := range map[string]string{segment: "tok", other: "other"} {
		require.NoError(t, os.MkdirAll(dir, 0o700))
		config := `{"mcpServers":{"crw":{"headers":{"Authorization":"Bearer ` + token + `"}},"crw_git":{"headers":{"Authorization":"Bearer ` + token + `"}}}}`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "mcp.json"), []byte(config), 0o600))
	}
	env := link.Env{Caller: double.McpEngine{Runner: "seg-1"}, Resolver: double.McpEngine{Runner: "seg-1"}, Home: home}

	found, err := runner.Find(context.Background(), env, scene.World{SpaceID: "s", ThreadID: "t"})

	require.NoError(t, err)
	require.Equal(t, scene.Runner{Segid: "seg-1", Token: "tok", Servers: []string{"crw", "crw_git"}}, found)
}

func TestFindRunnerFailures(t *testing.T) {
	bare := t.TempDir()
	tokenless := t.TempDir()
	dir := filepath.Join(tokenless, "runners", "seg-1-claude")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "mcp.json"), []byte(`{"mcpServers":{"crw":{}}}`), 0o600))
	tests := []struct {
		name string
		home string
	}{
		{name: "no config for the runner", home: bare},
		{name: "a config without a token", home: tokenless},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := link.Env{Caller: double.McpEngine{Runner: "seg-1"}, Resolver: double.McpEngine{Runner: "seg-1"}, Home: tc.home}

			_, err := runner.Find(context.Background(), env, scene.World{SpaceID: "s", ThreadID: "t"})

			require.ErrorIs(t, err, runner.ErrNoRunner)
		})
	}
}
