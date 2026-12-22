package shell_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestLauncherIsolatesTheAppFromTheHost(t *testing.T) {
	ctx := context.Background()
	t.Setenv("PATH", "/host/bin")
	t.Setenv("CROWBAR_FLOWS_FAKES", "/fakes")
	t.Setenv("HOST_ONLY", "leaked")
	_, home, stop := double.LaunchStub(ctx, t, double.StubConfig())
	env := double.LinesOf(t, home, double.EnvFile)
	require.NoError(t, stop(ctx))
	box := filepath.Dir(home.Root)
	want := []string{
		"HOME=" + home.Root,
		"PATH=/fakes:/usr/bin:/bin",
		"CROWBAR_HOME=" + home.Crowbar,
		"XDG_CONFIG_HOME=" + filepath.Join(home.Root, ".config"),
		"XDG_DATA_HOME=" + filepath.Join(home.Root, ".local", "share"),
		"XDG_CACHE_HOME=" + filepath.Join(home.Root, ".cache"),
		"XDG_STATE_HOME=" + filepath.Join(home.Root, ".local", "state"),
		"XDG_RUNTIME_DIR=" + filepath.Join(box, "run"),
		"TMPDIR=" + filepath.Join(box, "tmp"),
		"SHELL=/bin/sh",
		"LANG=C.UTF-8",
		"GIT_CONFIG_NOSYSTEM=1",
		"CLAUDE_CONFIG_DIR=" + filepath.Join(home.Root, ".claude"),
		"CROWBAR_PAGE_CONSOLE=1",
		"ZED_ALLOW_EMULATED_GPU=1",
	}
	require.Subset(t, env, want)
	require.NotContains(t, env, "HOST_ONLY=leaked")
	for _, dir := range []string{"run", "tmp"} {
		info, err := os.Stat(filepath.Join(box, dir))
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0o700), info.Mode().Perm())
	}
}

func TestLauncherPathNeedsNoFakeProviders(t *testing.T) {
	ctx := context.Background()
	t.Setenv("PATH", "/host/bin")
	t.Setenv("CROWBAR_FLOWS_FAKES", "")
	_, home, stop := double.LaunchStub(ctx, t, double.StubConfig())
	env := double.LinesOf(t, home, double.EnvFile)
	require.NoError(t, stop(ctx))
	require.Contains(t, env, "PATH=/usr/bin:/bin")
}

func TestLauncherKeepsTheSessionBusOutOfTheHostsSession(t *testing.T) {
	ctx := context.Background()
	dump := filepath.Join(t.TempDir(), "bus.env")
	t.Setenv(double.BusEnvEnv, dump)
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/host")
	_, home, stop := double.LaunchStub(ctx, t, double.StubConfig())
	require.NoError(t, stop(ctx))
	written, err := os.ReadFile(filepath.Clean(dump))
	require.NoError(t, err)
	require.Subset(t, strings.Split(string(written), "\n"), []string{
		"HOME=" + home.Root,
		"XDG_RUNTIME_DIR=" + filepath.Join(filepath.Dir(home.Root), "run"),
		"XDG_CONFIG_HOME=" + filepath.Join(home.Root, ".config"),
	})
}
