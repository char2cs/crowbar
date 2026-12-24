package provider_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/testutil/process"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	os.Exit(process.HelperMain(m))
}

func copyExecutable(
	t *testing.T,
	name string,
	dir string,
) string {
	t.Helper()
	body, err := os.ReadFile(os.Args[0])
	require.NoError(t, err)
	target := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(target, body, 0o700))
	return target
}

func startProvider(
	t *testing.T,
	path string,
	argv0 string,
	tag string,
) {
	t.Helper()
	cmd := &exec.Cmd{
		Path: path,
		Args: []string{argv0},
		Env:  []string{reap.EnvReapTag + "=" + tag, process.HelperMode + "=block"},
	}
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
}

func requireVerdict(
	t *testing.T,
	err error,
	escaped string,
) {
	t.Helper()
	if escaped == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, provider.ErrProviderEscaped)
	require.ErrorContains(t, err, escaped)
}

func TestVerifyProviders(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	fakes, host := filepath.Join(root, "fakes"), filepath.Join(root, "host")
	fake := copyExecutable(t, "claude", fakes)
	escapedPath := copyExecutable(t, "claude", host)
	other := copyExecutable(t, "sleep", host)
	tag := reap.NewReapTag()
	tests := []struct {
		name    string
		path    string
		argv0   string
		tag     string
		fakes   string
		escaped string
	}{
		{name: "fake provider", path: fake, argv0: "claude", tag: tag, fakes: fakes},
		{name: "real provider", path: escapedPath, argv0: "claude", tag: tag, fakes: fakes, escaped: escapedPath},
		{name: "real provider of another engine", path: escapedPath, argv0: "claude", tag: reap.NewReapTag(), fakes: fakes},
		{name: "not a provider", path: other, argv0: "sleep", tag: tag, fakes: fakes},
		{name: "no fakes dir configured", path: escapedPath, argv0: "claude", tag: tag},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			startProvider(t, tc.path, tc.argv0, tc.tag)

			requireVerdict(t, provider.VerifyProviders(context.Background(), tag, tc.fakes), tc.escaped)
		})
	}
}
