package render

import (
	"fmt"
	"os"
	"slices"
	"strings"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	envport "github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

const workingDirectoryEnv = "PWD="

type planning struct {
	bin envport.BinPath
}

func NewPlanner(
	bin envport.BinPath,
) Planner {
	return &planning{bin: bin}
}

func (p *planning) Build(
	d *spawn.AliasDescriptor,
	tctx template.Values,
	steps []spawn.Step,
	attachArgv []string,
) (
	plan *modelspawn.Plan,
	err error,
) {
	plan, err = spawn.Plan(d, tctx, os.Environ(), steps)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: spawn runner: build spawn plan: %w", err)
	}
	plan.Env = withPWD(plan.Env, tctx.Cwd)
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

func (p *planning) pointAtAttach(
	plan *modelspawn.Plan,
	attachArgv []string,
) {
	if len(attachArgv) == 0 {
		return
	}
	plan.Executable = p.bin.Resolve(attachArgv[0])
	plan.Argv = attachArgv[1:]
}
