package storm_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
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
	binary, err := engine.LocateBinary(os.Getenv)
	if err != nil {
		t.Skipf("the storm suite drives a built crowbar: %v", err)
	}
	config.Binary = binary
	config.Tables = os.DirFS("../binding")
	if config.Workdir == "" {
		config.Workdir = workdir(t)
	}
	ctx, cancel := context.WithTimeout(context.Background(), bootDeadline)
	defer cancel()
	rig, err := storm.Start(ctx, config)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rig.Stop(context.Background())) })
	return rig
}

func envOver(
	t *testing.T,
	rig *storm.Rig,
) storm.Env {
	t.Helper()
	return storm.Env{Caller: rig, Resolver: rig, NewDir: func() (string, error) { return spaceDir(t) }, Home: rig.Home(), Endpoint: rig.Endpoint}
}

func spaceDir(
	t *testing.T,
) (
	dir string,
	err error,
) {
	t.Helper()
	dir = filepath.Join(workdir(t), "space")
	return dir, engine.CopyFixture(fixtureSpace, dir)
}

func TestRigAnswersHealthAndSurvivesAKill(t *testing.T) {
	rig := startRig(t, storm.Config{})
	ctx, cancel := context.WithTimeout(context.Background(), bootDeadline)
	defer cancel()
	health, err := rig.Resolve(engine.V1, "health.get", nil)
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
	rig := startRig(t, storm.Config{Path: "/storm/shims:/usr/bin"})

	profile, err := os.ReadFile(filepath.Join(rig.Home(), ".profile"))

	require.NoError(t, err)
	require.Equal(t, "export PATH=\"/storm/shims:/usr/bin\"\n", string(profile))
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
