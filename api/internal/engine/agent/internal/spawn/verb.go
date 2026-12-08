package spawn

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const (
	verbSetEnv    = "set_env"
	verbWriteFile = "write_file"
	verbPassArg   = "pass_arg"
)

var ErrUnknownVerb = errors.New("agents: unknown inject verb")

func KnownVerb(
	verb string,
) bool {
	return slices.Contains([]string{verbSetEnv, verbWriteFile, verbPassArg}, verb)
}

func applyStep(
	step Step,
	ctx model.TemplateCtx,
	plan *model.SpawnPlan,
) error {
	args := stepArgs{raw: step.Args, ctx: ctx}
	switch step.Verb {
	case verbSetEnv:
		return setEnv(args, plan)
	case verbWriteFile:
		return writeFile(args, plan)
	case verbPassArg:
		return passArg(args, plan)
	}
	return fmt.Errorf("%w %q", ErrUnknownVerb, step.Verb)
}
