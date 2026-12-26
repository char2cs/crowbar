package shell_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestLauncherIsolatesTheAppFromTheHost(t *testing.T) {
	ctx := context.Background()
	t.Setenv("PATH", "/host/bin")
	t.Setenv("CROWBAR_FLOWS_FAKES", "/fakes")
	t.Setenv("HOST_ONLY", "leaked")
	t.Setenv("CROWBAR_HOME", "/host/crowbar")
	_, home, stop := double.LaunchStub(ctx, t, double.StubConfig())
	env := double.LinesOf(t, home, double.EnvFile)
	require.NoError(t, stop(ctx))
	box := filepath.Dir(home.Root)
	want := []string{
		"HOME=" + home.Root,
		"PATH=/fakes:/usr/bin:/bin",
		"XDG_CONFIG_HOME=" + filepath.Join(home.Root, ".config"),
		"XDG_DATA_HOME=" + filepath.Join(home.Root, ".local", "share"),
		"XDG_CACHE_HOME=" + filepath.Join(home.Root, ".cache"),
		"XDG_STATE_HOME=" + filepath.Join(home.Root, ".local", "state"),
		"XDG_RUNTIME_DIR=" + filepath.Join(box, "run"),
		"TMPDIR=" + filepath.Join(box, "tmp"),
		"SHELL=" + filepath.Join(box, "shell", "sh"),
		"LANG=C.UTF-8",
		"GIT_CONFIG_NOSYSTEM=1",
		"CLAUDE_CONFIG_DIR=" + filepath.Join(home.Root, ".claude"),
		"CROWBAR_PAGE_CONSOLE=1",
		"ZED_ALLOW_EMULATED_GPU=1",
	}
	require.Subset(t, env, want)
	require.NotContains(t, env, "HOST_ONLY=leaked")
	for _, pair := range env {
		require.False(t, strings.HasPrefix(pair, "CROWBAR_HOME="), pair)
	}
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

func script(
	t *testing.T,
	body string,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o700))
	return path
}

func dumpedEnvironment(
	t *testing.T,
	path string,
) []string {
	t.Helper()
	written, err := os.ReadFile(filepath.Clean(path))
	require.NoError(t, err)
	return strings.Split(strings.TrimSpace(string(written)), "\n")
}

func TestLauncherKeepsTheSessionBusOutOfTheHostsSession(t *testing.T) {
	ctx := context.Background()
	for name, value := range map[string]string{
		"DISPLAY":                  ":host",
		"WAYLAND_DISPLAY":          "wayland-host",
		"DBUS_SESSION_BUS_ADDRESS": "unix:path=/host-bus",
		"HOST_ONLY":                "leaked",
		"XDG_RUNTIME_DIR":          "/run/user/host",
		double.StubEnv:             double.StubXvfb,
	} {
		t.Setenv(name, value)
	}
	home, err := sandbox.NewHome(ctx, testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	busDump, managerDump := filepath.Join(home.Root, "bus.env"), filepath.Join(home.Root, "wm.env")
	config := double.StubConfig()
	config.Xvfb = os.Args[0]
	config.DBus = script(t, "env > \"$HOME/bus.env\"\necho "+double.StubBusAddress+" >&3\nexec sleep 600\n")
	config.WM = script(t, "env > \"$HOME/wm.tmp\"\nmv \"$HOME/wm.tmp\" \"$HOME/wm.env\"\nexec sleep 600\n")
	config.Xprop = script(t, "[ -s '"+managerDump+"' ] && echo 'window id #'\n")
	_, stop, err := shell.NewLauncher(config)(ctx, nil, home)
	require.NoError(t, err)
	require.NoError(t, stop(ctx))
	bus, manager := dumpedEnvironment(t, busDump), dumpedEnvironment(t, managerDump)
	for _, env := range [][]string{bus, manager} {
		require.Subset(t, env, []string{
			"HOME=" + home.Root,
			"XDG_RUNTIME_DIR=" + filepath.Join(filepath.Dir(home.Root), "run"),
			"XDG_CONFIG_HOME=" + filepath.Join(home.Root, ".config"),
		})
		for _, leaked := range []string{"DISPLAY=:host", "WAYLAND_DISPLAY=wayland-host", "DBUS_SESSION_BUS_ADDRESS=unix:path=/host-bus", "HOST_ONLY=leaked"} {
			require.NotContains(t, env, leaked)
		}
		require.Contains(t, strings.Join(env, "\n"), reap.EnvReapTag+"=")
	}
	require.Contains(t, manager, "DISPLAY=:"+double.StubDisplay)
	require.Contains(t, manager, "DBUS_SESSION_BUS_ADDRESS="+double.StubBusAddress)
}
