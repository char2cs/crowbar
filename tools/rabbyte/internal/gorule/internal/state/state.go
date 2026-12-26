package state

import "github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"

func FileRules() []rule.FileRule {
	return []rule.FileRule{
		initFuncCheck,
		packageVarCheck,
		panicCallCheck,
	}
}
