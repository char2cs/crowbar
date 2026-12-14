package extkit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestNewHome(t *testing.T) {
	parent := t.TempDir()
	home, err := extkit.NewHome(parent)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(parent, "home"), home.Root)
	require.DirExists(t, home.Root)
	require.DirExists(t, home.Logs)
	require.Equal(t, filepath.Join(home.Logs, "engine.log"), home.LogPath())
}

func TestNewHomeRefusesFileParent(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	_, err := extkit.NewHome(file)
	require.Error(t, err)
}

func TestHomeEnv(t *testing.T) {
	home := extkit.HarnessHome{Root: "/h", Logs: "/l"}
	env := home.Env(map[string]string{"CROWBAR_HOME": "/override", "EXTRA": "1"})
	require.Contains(t, env, "HOME=/h")
	require.Contains(t, env, "CROWBAR_HOME=/override")
	require.Contains(t, env, "EXTRA=1")
}
