package structure

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	ruleMove  = "move"
	effectRun = "run"
)

func deniedMove(
	rules []shape.ConstraintRule,
) (
	rule shape.ConstraintRule,
	found bool,
) {
	return pickMove(rules, effectDeny)
}

func runMove(
	rules []shape.ConstraintRule,
) (
	rule shape.ConstraintRule,
	found bool,
) {
	return pickMove(rules, effectRun)
}

func pickMove(
	rules []shape.ConstraintRule,
	effect string,
) (
	rule shape.ConstraintRule,
	found bool,
) {
	at := slices.IndexFunc(rules, func(candidate shape.ConstraintRule) bool {
		return string(candidate.On) == ruleMove && string(candidate.Effect) == effect
	})
	if at < 0 {
		return shape.ConstraintRule{}, false
	}
	return rules[at], true
}
