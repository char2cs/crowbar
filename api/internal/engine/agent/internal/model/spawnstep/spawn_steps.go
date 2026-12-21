package spawnstep

import (
	"fmt"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

const (
	PassArgVerb    = "pass_arg"
	positionalKey  = "positional"
	argKey         = "arg"
	positionalJoin = "\n\n"
)

func BuildSteps(
	sessionSteps []modelspawn.Step,
	selectionSteps []modelspawn.Step,
	finalSteps []modelspawn.Step,
) []modelspawn.Step {
	steps := append(append([]modelspawn.Step{}, sessionSteps...), selectionSteps...)
	return append(steps, finalSteps...)
}

func BuildStepsWithContext(
	sessionSteps []modelspawn.Step,
	selectionSteps []modelspawn.Step,
	contextSteps []modelspawn.Step,
	finalSteps []modelspawn.Step,
) []modelspawn.Step {
	steps := append(append([]modelspawn.Step{}, sessionSteps...), selectionSteps...)
	if merged, ok := mergeLeadingPositional(contextSteps, finalSteps); ok {
		return append(steps, merged...)
	}
	return append(append(steps, contextSteps...), finalSteps...)
}

func mergeLeadingPositional(
	context []modelspawn.Step,
	final []modelspawn.Step,
) (
	merged []modelspawn.Step,
	ok bool,
) {
	if len(context) != 1 || !isBarePositional(context[0]) {
		return nil, false
	}
	if len(final) == 0 || !isBarePositional(final[len(final)-1]) {
		return nil, false
	}
	merged = append([]modelspawn.Step{}, final...)
	last := merged[len(merged)-1]
	joined := stepText(context[0].Args[positionalKey]) + positionalJoin + stepText(last.Args[positionalKey])
	merged[len(merged)-1] = modelspawn.Step{Verb: last.Verb, Args: map[string]any{positionalKey: joined}}
	return merged, true
}

func isBarePositional(
	step modelspawn.Step,
) bool {
	if step.Verb != PassArgVerb {
		return false
	}
	_, hasPositional := step.Args[positionalKey]
	_, hasArg := step.Args[argKey]
	return hasPositional && !hasArg
}

func stepText(
	value any,
) string {
	if value == nil {
		return ""
	}
	if text, isText := value.(string); isText {
		return text
	}
	return fmt.Sprintf("%v", value)
}
