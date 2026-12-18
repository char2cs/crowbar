package layout

import "github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"

func FileRules() []rule.FileRule {
	return []rule.FileRule{
		fileSizeCheck,
		typeFileCheck,
	}
}

func PackageRules() []rule.PackageRule {
	return []rule.PackageRule{
		missingTestCheck,
		orphanTestCheck,
	}
}
