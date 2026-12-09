package prompt

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const passArgVerb = "pass_arg"

func resumeInjectionSteps(
	args SessionArgs,
	d *mapping.AliasDescriptor,
	sessionID string,
) []model.SpawnStep {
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
	steps []model.SpawnStep,
) {
	parts := strings.Fields((model.TemplateCtx{ID: sessionID}).Replacer().Replace(arg))
	steps = make([]model.SpawnStep, 0, len(parts))
	for _, part := range parts {
		steps = append(steps, model.SpawnStep{Verb: passArgVerb, Args: map[string]any{"positional": part}})
	}
	return steps
}
