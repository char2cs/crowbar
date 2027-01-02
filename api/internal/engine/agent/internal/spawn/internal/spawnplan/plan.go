package spawnplan

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/procenv"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const optionsEnd = "--"

var ErrForbiddenFlag = errors.New("agents: forbidden flag")

func Plan(
	d *descriptor.Descriptor,
	ctx template.Values,
	baseEnv []string,
	extra []spawn.Step,
) (
	plan *spawn.Plan,
	err error,
) {
	plan = &spawn.Plan{
		Executable: binpath.Resolve(d.Spawn.Cmd),
		Cwd:        ctx.Cwd,
		TmpDir:     ctx.Tmp,
		Env:        procenv.ClearEnv(baseEnv, d.Spawn.Env.Clear),
		Cleanup:    func() { removeScratch(ctx.Tmp) },
	}
	PrependArgs(d, ctx, plan)
	plan.Env = append(plan.Env, ctx.Tools.Env...)

	if err := injectWithTools(d, ctx, plan, extra); err != nil {
		plan.Cleanup()
		return nil, err
	}
	if err := checkForbidden(d, plan.Argv); err != nil {
		plan.Cleanup()
		return nil, err
	}
	return plan, nil
}

func checkForbidden(
	d *descriptor.Descriptor,
	argv []string,
) error {
	for _, token := range optionTokens(argv) {
		if slices.Contains(d.Spawn.ForbidFlags, token) {
			return fmt.Errorf("%w %q for provider %q", ErrForbiddenFlag, token, d.ID)
		}
	}
	return nil
}

func optionTokens(
	argv []string,
) []string {
	end := slices.Index(argv, optionsEnd)
	if end < 0 {
		return argv
	}
	return argv[:end]
}

func removeScratch(
	dir string,
) {
	if err := os.RemoveAll(dir); err != nil {
		slog.Warn("agents: spawn: remove the scratch directory", "dir", dir, "err", err)
	}
}
