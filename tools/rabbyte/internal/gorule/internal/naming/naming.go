package naming

import "github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"

func PackageRules() []rule.PackageRule {
	return []rule.PackageRule{
		bannedNameCheck,
		packageNameCheck,
		stutterCheck,
	}
}

func FileRules() []rule.FileRule {
	return []rule.FileRule{
		importShadowCheck,
	}
}
