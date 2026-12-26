package flow

import "github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"

func FileRules() []rule.FileRule {
	return []rule.FileRule{
		depthCheck,
		elseCheck,
		conditionCheck,
	}
}
