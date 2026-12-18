package signature

import "github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"

func FileRules() []rule.FileRule {
	return []rule.FileRule{
		paramsCheck,
		namedReturnCheck,
		boolParamCheck,
		contextCheck,
	}
}
