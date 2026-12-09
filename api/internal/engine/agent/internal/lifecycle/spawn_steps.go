package lifecycle

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const (
	positionalKey  = "positional"
	argKey         = "arg"
	positionalJoin = "\n\n"
)

func BuildSteps(
	sessionSteps []spawn.Step,
	selectionSteps []spawn.Step,
	finalSteps []spawn.Step,
) []spawn.Step {
	steps := append(append([]spawn.Step{}, sessionSteps...), selectionSteps...)
	return append(steps, finalSteps...)
}

func BuildStepsWithContext(
	sessionSteps []spawn.Step,
	selectionSteps []spawn.Step,
	contextSteps []spawn.Step,
	finalSteps []spawn.Step,
) []spawn.Step {
	steps := append(append([]spawn.Step{}, sessionSteps...), selectionSteps...)
	if merged, ok := mergeLeadingPositional(contextSteps, finalSteps); ok {
		return append(steps, merged...)
	}
	return append(append(steps, contextSteps...), finalSteps...)
}

func mergeLeadingPositional(
	context []spawn.Step,
	final []spawn.Step,
) (
	merged []spawn.Step,
	ok bool,
) {
	if len(context) != 1 || !isBarePositional(context[0]) {
		return nil, false
	}
	if len(final) == 0 || !isBarePositional(final[len(final)-1]) {
		return nil, false
	}
	merged = append([]spawn.Step{}, final...)
	last := merged[len(merged)-1]
	joined := stepText(context[0].Args[positionalKey]) + positionalJoin + stepText(last.Args[positionalKey])
	merged[len(merged)-1] = spawn.Step{Verb: last.Verb, Args: map[string]any{positionalKey: joined}}
	return merged, true
}

func isBarePositional(
	step spawn.Step,
) bool {
	if step.Verb != passArgVerb {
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
