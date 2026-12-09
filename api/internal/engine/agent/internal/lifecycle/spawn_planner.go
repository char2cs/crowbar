package lifecycle

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const workingDirectoryEnv = "PWD="

type SpawnPlanner struct {
	injector SpawnInjector
}

func NewSpawnPlanner(
	injector SpawnInjector,
) *SpawnPlanner {
	return &SpawnPlanner{injector: injector}
}

func (p *SpawnPlanner) Build(
	ctx context.Context,
	d *descriptor.Descriptor,
	tctx model.TemplateCtx,
	steps []spawn.Step,
	attachArgv []string,
) (
	plan *model.SpawnPlan,
	err error,
) {
	injection, err := p.injector.Inject(ctx, mcpinject.Request{
		RunnerID:    tctx.Segid,
		ProviderID:  tctx.Provider,
		TmpDir:      tctx.Tmp,
		RelayID:     tctx.RelayID,
		RelayDir:    tctx.RelayDir,
		CrowbarBin:  tctx.CrowbarBin,
		CrowbarHome: tctx.CrowbarHome,
		DaemonHost:  tctx.DaemonHost,
	})
	if err != nil {
		return nil, fmt.Errorf("lifecycle: spawn runner: inject mcp: %w", err)
	}
	plan, err = spawn.Plan(d, tctx, os.Environ(), steps)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: spawn runner: build spawn plan: %w", err)
	}
	plan.Argv = append(plan.Argv, injection.Args...)
	plan.Env = withPWD(append(plan.Env, injection.Env...), tctx.Cwd)
	pointAtAttach(plan, attachArgv)
	return plan, nil
}

func withPWD(
	env []string,
	dir string,
) []string {
	kept := slices.DeleteFunc(slices.Clone(env), func(entry string) bool {
		return strings.HasPrefix(entry, workingDirectoryEnv)
	})
	return append(kept, workingDirectoryEnv+dir)
}

func pointAtAttach(
	plan *model.SpawnPlan,
	attachArgv []string,
) {
	if len(attachArgv) == 0 {
		return
	}
	plan.Executable = binpath.Resolve(attachArgv[0])
	plan.Argv = attachArgv[1:]
}
