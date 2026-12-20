package launch

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const workingDirectoryEnv = "PWD="

type SpawnPlanner interface {
	Build(
		ctx context.Context,
		d *spawn.AliasDescriptor,
		tctx template.Values,
		steps []spawn.Step,
		attachArgv []string,
	) (
		plan *modelspawn.Plan,
		err error,
	)
}

type spawnPlanner struct {
	injector SpawnInjector
	bin      port.BinPath
}

func NewSpawnPlanner(
	injector SpawnInjector,
	bin port.BinPath,
) SpawnPlanner {
	return &spawnPlanner{injector: injector, bin: bin}
}

func (p *spawnPlanner) Build(
	ctx context.Context,
	d *spawn.AliasDescriptor,
	tctx template.Values,
	steps []spawn.Step,
	attachArgv []string,
) (
	plan *modelspawn.Plan,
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
	plan, err = spawn.Plan(d, tctx, os.Environ(), injection.Args, steps)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: spawn runner: build spawn plan: %w", err)
	}
	plan.Env = withPWD(append(plan.Env, injection.Env...), tctx.Cwd)
	p.pointAtAttach(plan, attachArgv)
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

func (p *spawnPlanner) pointAtAttach(
	plan *modelspawn.Plan,
	attachArgv []string,
) {
	if len(attachArgv) == 0 {
		return
	}
	plan.Executable = p.bin.Resolve(attachArgv[0])
	plan.Argv = attachArgv[1:]
}
