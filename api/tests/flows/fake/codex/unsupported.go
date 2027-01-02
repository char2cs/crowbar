package codex

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/dispatch"
	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/toolcall"
)

func unsupportedKind(
	steps []sequence.Step,
) (
	kind contract.Kind,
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
	step sequence.Step,
) bool {
	if _, known := dispatch.HandlerFor(step.Kind); !known {
		return true
	}
	return asksQuestions(step) || servesPage(step)
}

func asksQuestions(
	step sequence.Step,
) bool {
	switch action := step.Action.(type) {
	case *inquiry.Ask:
		return len(action.Questions) > 0
	case *toolcall.Tool:
		return action.Ask != nil && len(action.Ask.Questions) > 0
	}
	return false
}

func servesPage(
	step sequence.Step,
) bool {
	call, isCall := step.Action.(*toolcall.MCP)
	return isCall && call.Page != ""
}

func nestedSteps(
	step sequence.Step,
) []sequence.Step {
	switch action := step.Action.(type) {
	case *sequence.Subagent:
		return action.Steps
	case *sequence.Repeat:
		return action.Steps
	}
	return nil
}
