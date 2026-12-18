package spawn

import (
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

const (
	argKeyPositional = "positional"
	argKeyFlag       = "arg"
	argKeyValue      = "value"
)

func passArg(
	args stepArgs,
	plan *modelspawn.Plan,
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
