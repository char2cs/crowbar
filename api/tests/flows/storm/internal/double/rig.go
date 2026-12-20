package double

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
)

const BootDeadline = 2 * time.Minute

type Reporter interface {
	Helper()
	Cleanup(func())
	Context() context.Context
	Skipf(format string, args ...any)
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

func Workdir(
	t Reporter,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "storm-*")
	if err != nil {
		t.Fatalf("workdir: %v", err)
	}
	t.Cleanup(func() {
		if removeErr := os.RemoveAll(dir); removeErr != nil {
			t.Errorf("remove workdir: %v", removeErr)
		}
	})
	return dir
}

func StartRig(
	t Reporter,
	config storm.Config,
) *storm.Rig {
	t.Helper()
	binary, err := daemon.LocateBinary(os.Getenv)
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
	if err != nil {
		t.Fatalf("start rig: %v", err)
	}
	t.Cleanup(func() {
		if stopErr := rig.Stop(context.WithoutCancel(t.Context())); stopErr != nil {
			t.Errorf("stop rig: %v", stopErr)
		}
	})
	return rig
}

func NewDirIn(
	t Reporter,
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
	t Reporter,
	rig *storm.Rig,
) link.Env {
	t.Helper()
	return link.Env{Caller: rig, Resolver: rig, NewDir: NewDirIn(t), Home: rig.Home(), Endpoint: rig.Endpoint}
}

func SpaceDir(
	t Reporter,
) (
	dir string,
	err error,
) {
	t.Helper()
	dir = filepath.Join(Workdir(t), "space")
	return dir, stage.CopyFixture(FixtureSpace(), dir)
}

func RigConfig(
	t Reporter,
	script string,
) (
	config storm.Config,
) {
	t.Helper()
	if script == "" {
		return config
	}
	path, err := filepath.Abs(filepath.Join(ProviderScripts(), script))
	if err != nil {
		t.Fatalf("rig config: %v", err)
	}
	config.Provider = path
	return config
}
