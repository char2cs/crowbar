package stepverb

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
)

const (
	verbSetEnv    = "set_env"
	VerbWriteFile = "write_file"
	verbPassArg   = "pass_arg"
)

var ErrUnknownVerb = errors.New("agents: unknown inject verb")

func ApplyStep(
	step runstep.Step,
	ctx template.Values,
	plan *spawn.Plan,
) error {
	args := runstep.StepArgs{Raw: step.Args, Ctx: ctx}
	switch step.Verb {
	case verbSetEnv:
		return setEnv(args, plan)
	case VerbWriteFile:
		return writeFile(args, plan)
	case verbPassArg:
		return passArg(args, plan)
	}
	return fmt.Errorf("%w %q", ErrUnknownVerb, step.Verb)
}
