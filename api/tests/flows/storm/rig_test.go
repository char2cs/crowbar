package storm_test

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

const (
	bootDeadline = 2 * time.Minute
	fixtureSpace = "../fixture/spaces/main"
)

func workdir(
	t *testing.T,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "storm-*")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	return dir
}

func startRig(
	t *testing.T,
	config storm.Config,
) *storm.Rig {
	t.Helper()
	binary, err := daemon.LocateBinary(os.Getenv)
	if err != nil {
		t.Skipf("the storm suite drives a built crowbar: %v", err)
	}
	config.Binary = binary
	config.Tables = os.DirFS("../binding")
	if config.Workdir == "" {
		config.Workdir = workdir(t)
	}
	ctx, cancel := context.WithTimeout(t.Context(), bootDeadline)
	defer cancel()
	rig, err := storm.Start(ctx, config)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rig.Stop(context.WithoutCancel(t.Context()))) })
	return rig
}

func newDirIn(
	t *testing.T,
) func() (string, error) {
	t.Helper()
	return func() (
		string,
		error,
	) {
		return spaceDir(t)
	}
}

func envOver(
	t *testing.T,
	rig *storm.Rig,
) storm.Env {
	t.Helper()
	return storm.Env{Caller: rig, Resolver: rig, NewDir: newDirIn(t), Home: rig.Home(), Endpoint: rig.Endpoint}
}

func spaceDir(
	t *testing.T,
) (
	dir string,
	err error,
) {
	t.Helper()
	dir = filepath.Join(workdir(t), "space")
	return dir, stage.CopyFixture(fixtureSpace, dir)
}

func TestRigAnswersHealthAndSurvivesAKill(t *testing.T) {
	rig := startRig(t, storm.Config{})
	ctx, cancel := context.WithTimeout(context.Background(), bootDeadline)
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
			rig := startRig(t, storm.Config{Path: path})
			profile := filepath.Join(rig.Home(), ".profile")

			printed, err := exec.CommandContext(t.Context(), "sh", "-c", `. "$1" && printf %s "$PATH"`, "sh", profile).Output()

			require.NoError(t, err)
			require.Equal(t, path, string(printed))
		})
	}
}

func rigConfig(
	t *testing.T,
	script string,
) (
	config storm.Config,
) {
	t.Helper()
	if script == "" {
		return config
	}
	path, err := filepath.Abs(filepath.Join(providerScripts, script))
	require.NoError(t, err)
	config.Provider = path
	return config
}
