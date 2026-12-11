package structure

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const (
	ruleMove  = "move"
	effectRun = "run"
)

func deniedMove(
	rules []extension.ConstraintRule,
) (
	rule extension.ConstraintRule,
	found bool,
) {
	return pickMove(rules, effectDeny)
}

func runMove(
	rules []extension.ConstraintRule,
) (
	rule extension.ConstraintRule,
	found bool,
) {
	return pickMove(rules, effectRun)
}

func pickMove(
	rules []extension.ConstraintRule,
	effect string,
) (
	rule extension.ConstraintRule,
	found bool,
) {
	at := slices.IndexFunc(rules, func(candidate extension.ConstraintRule) bool {
		return string(candidate.On) == ruleMove && string(candidate.Effect) == effect
	})
	if at < 0 {
		return extension.ConstraintRule{}, false
	}
	return rules[at], true
}
