package launch

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
)

const passArgVerb = "pass_arg"

func resumeInjectionSteps(
	args capability.SessionArgs,
	d *mapping.AliasDescriptor,
	sessionID string,
) []spawn.Step {
	arg, declared := args.ResumeArg(d)
	if sessionID == "" || !declared {
		return nil
	}
	return sessionArgSteps(arg, sessionID)
}

func sessionArgSteps(
	arg string,
	sessionID string,
) (
	steps []spawn.Step,
) {
	parts := strings.Fields((template.Ctx{ID: sessionID}).Replacer().Replace(arg))
	steps = make([]spawn.Step, 0, len(parts))
	for _, part := range parts {
		steps = append(steps, spawn.Step{Verb: passArgVerb, Args: map[string]any{"positional": part}})
	}
	return steps
}
