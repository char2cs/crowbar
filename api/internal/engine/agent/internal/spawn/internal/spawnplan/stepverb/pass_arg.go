package stepverb

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
)

const (
	argKeyPositional = "positional"
	argKeyFlag       = "arg"
	argKeyValue      = "value"
)

func passArg(
	args spawnarg.StepArgs,
	plan *spawn.Plan,
) error {
	if args.Present(argKeyPositional) {
		plan.Argv = append(plan.Argv, args.String(argKeyPositional))
		return nil
	}
	plan.Argv = append(plan.Argv, args.String(argKeyFlag))
	if args.Present(argKeyValue) {
		plan.Argv = append(plan.Argv, args.String(argKeyValue))
	}
	return nil
}
