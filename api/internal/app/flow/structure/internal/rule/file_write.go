package rule

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	ruleFileWrite = "file-write"
	effectDeny    = "deny"
)

func DeniedFileWrite(
	rules []shape.ConstraintRule,
) (
	rule shape.ConstraintRule,
	found bool,
) {
	at := slices.IndexFunc(rules, func(candidate shape.ConstraintRule) bool {
		return string(candidate.On) == ruleFileWrite && string(candidate.Effect) == effectDeny
	})
	if at < 0 {
		return shape.ConstraintRule{}, false
	}
	return rules[at], true
}
