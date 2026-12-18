package double

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
)

const (
	BootDeadline = 2 * time.Minute
)

func Workdir(
	t *testing.T,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "storm-*")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	return dir
}

func StartRig(
	t *testing.T,
	config storm.Config,
) *storm.Rig {
	t.Helper()
	binary, err := engine.LocateBinary(os.Getenv)
	if err != nil {
		t.Skipf("the storm suite drives a built crowbar: %v", err)
	}
	config.Binary = binary
	config.Tables = Tables()
	if config.Workdir == "" {
		config.Workdir = Workdir(t)
	}
	ctx, cancel := context.WithTimeout(t.Context(), BootDeadline)
	defer cancel()
	rig, err := storm.Start(ctx, config)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rig.Stop(context.WithoutCancel(t.Context()))) })
	return rig
}

func NewDirIn(
	t *testing.T,
) func() (string, error) {
	t.Helper()
	return func() (
		string,
		error,
	) {
		return SpaceDir(t)
	}
}

func EnvOver(
	t *testing.T,
	rig *storm.Rig,
) link.Env {
	t.Helper()
	return link.Env{Caller: rig, Resolver: rig, NewDir: NewDirIn(t), Home: rig.Home(), Endpoint: rig.Endpoint}
}

func SpaceDir(
	t *testing.T,
) (
	dir string,
	err error,
) {
	t.Helper()
	dir = filepath.Join(Workdir(t), "space")
	return dir, engine.CopyFixture(FixtureSpace(), dir)
}

func RigConfig(
	t *testing.T,
	script string,
) (
	config storm.Config,
) {
	t.Helper()
	if script == "" {
		return config
	}
	path, err := filepath.Abs(filepath.Join(ProviderScripts(), script))
	require.NoError(t, err)
	config.Provider = path
	return config
}
