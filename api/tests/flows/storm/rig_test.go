package storm_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
)

func TestRigAnswersHealthAndSurvivesAKill(t *testing.T) {
	rig := double.StartRig(t, storm.Config{})
	ctx, cancel := context.WithTimeout(context.Background(), double.BootDeadline)
	defer cancel()
	health, err := rig.Resolve(daemon.V1, "health.get", nil)
	require.NoError(t, err)

	answer, err := rig.Do(ctx, health)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, answer.Status)

	require.NoError(t, rig.Kill(ctx))
	require.NoError(t, rig.Healthy(ctx))
	answer, err = rig.Do(ctx, health)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, answer.Status)
}

func TestRigPinsTheLoginPathToTheConfiguredPath(t *testing.T) {
	for _, path := range []string{
		"/storm/shims:/usr/bin",
		"/storm/$HOME/shims:/usr/bin",
		"/storm/`id`/shims:/usr/bin",
		"/storm/it's/shims:/usr/bin",
		"/storm/$x`y`'z:/usr/bin",
	} {
		t.Run(path, func(t *testing.T) {
			require.Equal(t, path, bootPathOf(t, path))
		})
	}
}

func bootPathOf(
	t *testing.T,
	path string,
) string {
	t.Helper()
	workdir := t.TempDir()
	home := filepath.Join(workdir, "home")
	require.NoError(t, os.MkdirAll(home, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(home, ".profile"), []byte("export PATH=/host/bin:$PATH\n"), 0o600))
	binary := filepath.Join(t.TempDir(), "crowbar")
	body := "#!/bin/sh\n" + testkit.PathsBranch + "\"$SHELL\" -l -c 'printf %s \"$PATH\"' > \"$HOME/boot-path\"\nexit 1\n"
	require.NoError(t, os.WriteFile(binary, []byte(body), 0o700))

	_, err := storm.Start(t.Context(), storm.Config{
		Binary:  daemon.Binary{Path: binary},
		Tables:  double.Tables(),
		Workdir: workdir,
		Path:    path,
	})

	require.ErrorIs(t, err, engine.ErrExitedEarly)
	printed, err := os.ReadFile(filepath.Join(home, "boot-path"))
	require.NoError(t, err)
	return string(printed)
}
