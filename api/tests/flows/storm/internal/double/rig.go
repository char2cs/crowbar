package double

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
)

const BootDeadline = 2 * time.Minute

func Workdir(
	tb testing.TB,
) string {
	tb.Helper()
	dir, err := os.MkdirTemp("", "storm-*")
	if err != nil {
		tb.Fatalf("workdir: %v", err)
	}
	tb.Cleanup(func() {
		if removeErr := os.RemoveAll(dir); removeErr != nil {
			tb.Errorf("remove workdir: %v", removeErr)
		}
	})
	return dir
}

func StartRig(
	tb testing.TB,
	config storm.Config,
) *storm.Rig {
	tb.Helper()
	binary, err := daemon.LocateBinary(os.Getenv)
	if err != nil {
		tb.Skipf("the storm suite drives a built crowbar: %v", err)
	}
	config.Binary = binary
	config.Tables = Tables()
	if config.Workdir == "" {
		config.Workdir = Workdir(tb)
	}
	ctx, cancel := context.WithTimeout(tb.Context(), BootDeadline)
	defer cancel()
	rig, err := storm.Start(ctx, config)
	if err != nil {
		tb.Fatalf("start rig: %v", err)
	}
	tb.Cleanup(func() {
		if stopErr := rig.Stop(context.WithoutCancel(tb.Context())); stopErr != nil {
			tb.Errorf("stop rig: %v", stopErr)
		}
	})
	return rig
}

func NewDirIn(
	tb testing.TB,
) func() (string, error) {
	tb.Helper()
	return func() (
		string,
		error,
	) {
		return SpaceDir(tb)
	}
}

func EnvOver(
	tb testing.TB,
	rig *storm.Rig,
) link.Env {
	tb.Helper()
	return link.Env{Caller: rig, Resolver: rig, NewDir: NewDirIn(tb), Home: rig.Home(), Endpoint: rig.Endpoint}
}

func SpaceDir(
	tb testing.TB,
) (
	dir string,
	err error,
) {
	tb.Helper()
	dir = filepath.Join(Workdir(tb), "space")
	return dir, stage.CopyFixture(FixtureSpace(), dir)
}

func RigConfig(
	tb testing.TB,
	script string,
) (
	config storm.Config,
) {
	tb.Helper()
	if script == "" {
		return config
	}
	path, err := filepath.Abs(filepath.Join(ProviderScripts(), script))
	if err != nil {
		tb.Fatalf("rig config: %v", err)
	}
	config.Provider = path
	return config
}
