package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

func TestNewHome(t *testing.T) {
	parent := t.TempDir()
	homeDir, err := config.NewHome(parent, crowbar.HomeEnvName)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(parent, "home"), homeDir.Root)
	require.DirExists(t, homeDir.Root)
	require.DirExists(t, homeDir.Logs)
	require.Equal(t, filepath.Join(homeDir.Logs, "engine.log"), homeDir.LogPath())
}

func TestNewHomeRefusesFileParent(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	_, err := config.NewHome(file, crowbar.HomeEnvName)
	require.Error(t, err)
}

func TestHomeEnv(t *testing.T) {
	homeDir := config.Home{Root: "/h", Logs: "/l", HomeEnv: "CUSTOM_HOME"}
	env := homeDir.Env(map[string]string{"EXTRA": "1"})
	require.Contains(t, env, "HOME=/h")
	require.Contains(t, env, "CUSTOM_HOME=/h")
	override := homeDir.Env(map[string]string{"CUSTOM_HOME": "/override"})
	require.Contains(t, override, "CUSTOM_HOME=/override")
	require.Contains(t, env, "EXTRA=1")
}

func TestNewHomeRefusesEmptyEnvName(t *testing.T) {
	_, err := config.NewHome(t.TempDir(), "")
	require.ErrorIs(t, err, config.ErrNoHomeEnv)
}
