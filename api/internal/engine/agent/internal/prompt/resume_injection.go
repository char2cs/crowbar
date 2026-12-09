package prompt

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const passArgVerb = "pass_arg"

func resumeInjectionSteps(
	d *descriptor.Descriptor,
	sessionID string,
) []spawn.Step {
	arg, declared := spawn.ResumeArg(d)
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
	parts := strings.Fields(spawn.Expand(arg, model.TemplateCtx{ID: sessionID}))
	steps = make([]spawn.Step, 0, len(parts))
	for _, part := range parts {
		steps = append(steps, spawn.Step{Verb: passArgVerb, Args: map[string]any{"positional": part}})
	}
	return steps
}
