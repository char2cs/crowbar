package design

import "github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"

func PackageRules() []rule.PackageRule {
	return []rule.PackageRule{
		sentinelCheck,
		constructorCheck,
		statelessTypeCheck,
		bigInterfaceCheck,
		exportedImplCheck,
	}
}
