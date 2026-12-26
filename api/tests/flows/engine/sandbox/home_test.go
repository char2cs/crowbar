package sandbox_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

func TestNewHome(t *testing.T) {
	parent := t.TempDir()
	home, err := sandbox.NewHome(t.Context(), parent, testkit.PathsBinary(t))
	require.NoError(t, err)
	require.Equal(t, filepath.Join(parent, "home"), home.Root)
	require.DirExists(t, home.Root)
	require.DirExists(t, home.Logs)
	require.Equal(t, filepath.Join(home.Logs, "engine.log"), home.LogPath())
}

func TestNewHomeGivesGitAnIdentity(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	for key, want := range map[string]string{"user.name": "Flows", "user.email": "flows@example.invalid"} {
		cmd := exec.CommandContext(t.Context(), "git", "config", "--global", key)
		cmd.Env = append(os.Environ(), "HOME="+home.Root, "GIT_CONFIG_GLOBAL="+filepath.Join(home.Root, ".gitconfig"))
		out, runErr := cmd.Output()
		require.NoError(t, runErr)
		require.Equal(t, want, strings.TrimSpace(string(out)))
	}
}

func TestNewHomeUnderFile(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	_, err := sandbox.NewHome(t.Context(), blocker, testkit.PathsBinary(t))
	require.Error(t, err)
}

func TestHomeEnv(t *testing.T) {
	t.Setenv("PATH", "/bin")
	tests := []struct {
		name  string
		extra map[string]string
		want  []string
	}{
		{
			name: "fresh home only",
			want: []string{"HOME=/h", "PATH=/bin"},
		},
		{
			name:  "extra overrides and sorts",
			extra: map[string]string{"PATH": "/x:/bin", "A": "1"},
			want:  []string{"A=1", "HOME=/h", "PATH=/x:/bin"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, sandbox.Home{Root: "/h"}.Env(tc.extra))
		})
	}
}

func TestHomeEnvPutsTheFakeProvidersFirst(t *testing.T) {
	tests := []struct {
		name  string
		fakes string
		want  string
	}{
		{name: "unset keeps the path", want: "PATH=/bin"},
		{name: "set goes first", fakes: "/fakes", want: "PATH=/fakes:/bin"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PATH", "/bin")
			t.Setenv("CROWBAR_FLOWS_FAKES", tc.fakes)
			require.Contains(t, sandbox.Home{Root: "/h"}.Env(nil), tc.want)
		})
	}
}

func TestNewHomeAsksTheBinaryForTheCrowbarDir(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home.Root, testkit.StubCrowbarDir), home.Crowbar)
	require.Equal(t, filepath.Join(home.Crowbar, "tls", "cert.pem"), home.TLSCert())
}

func TestNewHomeRefusesABinaryThatReportsNoHome(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(binary, []byte("#!/bin/sh\necho '{}'\n"), 0o700))
	_, err := sandbox.NewHome(t.Context(), t.TempDir(), binary)
	require.ErrorIs(t, err, sandbox.ErrNoCrowbarHome)
}

func TestHomeShellReadsNoLoginFile(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	other := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(other, "claude"), []byte("#!/bin/sh\n"), 0o700))
	profile := "export PATH=" + other + ":$PATH\n"
	for _, name := range []string{".profile", ".env-file"} {
		require.NoError(t, os.WriteFile(filepath.Join(home.Root, name), []byte(profile), 0o600))
	}
	env := home.Env(map[string]string{"PATH": "/usr/bin:/bin", "ENV": filepath.Join(home.Root, ".env-file")})
	tests := []struct {
		name string
		args []string
	}{
		{name: "login", args: []string{"-l", "-c"}},
		{name: "long login", args: []string{"--login", "-c"}},
		{name: "interactive", args: []string{"-i", "-c"}},
		{name: "plain", args: []string{"-c"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), shellOf(env), append(tc.args, `printf %s "$PATH"`)...)
			cmd.Env = env
			out, runErr := cmd.Output()
			require.NoError(t, runErr)
			require.Equal(t, "/usr/bin:/bin", string(out))
		})
	}
}

func shellOf(
	env []string,
) string {
	for _, pair := range env {
		if value, ok := strings.CutPrefix(pair, "SHELL="); ok {
			return value
		}
	}
	return "/bin/sh"
}
