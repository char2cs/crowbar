package design

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func Sentinel(pkg *source.Package) []finding.Finding {
	return sentinelCheck(pkg)
}

func Constructor(pkg *source.Package) []finding.Finding {
	return constructorCheck(pkg)
}

func StatelessType(pkg *source.Package) []finding.Finding {
	return statelessTypeCheck(pkg)
}

func BigInterface(pkg *source.Package) []finding.Finding {
	return bigInterfaceCheck(pkg)
}

func ExportedImpl(pkg *source.Package) []finding.Finding {
	return exportedImplCheck(pkg)
}
