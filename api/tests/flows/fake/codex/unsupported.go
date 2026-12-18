package codex

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/dispatch"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func unsupportedKind(
	steps []script.Step,
) (
	kind script.Kind,
	found bool,
) {
	for _, step := range steps {
		if unsupportedStep(step) {
			return step.Kind, true
		}
		if kind, found = unsupportedKind(nestedSteps(step)); found {
			return kind, true
		}
	}
	return "", false
}

func unsupportedStep(
	step script.Step,
) bool {
	if _, known := dispatch.HandlerFor(step.Kind); !known {
		return true
	}
	return asksQuestions(step)
}

func asksQuestions(
	step script.Step,
) bool {
	switch action := step.Action.(type) {
	case *script.Ask:
		return len(action.Questions) > 0
	case *script.Tool:
		return action.Ask != nil && len(action.Ask.Questions) > 0
	}
	return false
}

func nestedSteps(
	step script.Step,
) []script.Step {
	switch action := step.Action.(type) {
	case *script.Subagent:
		return action.Steps
	case *script.Repeat:
		return action.Steps
	}
	return nil
}
