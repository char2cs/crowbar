package state

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func InitFunc(file *source.File) []finding.Finding {
	return initFuncCheck(file)
}

func PackageVar(file *source.File) []finding.Finding {
	return packageVarCheck(file)
}

func PanicCall(file *source.File) []finding.Finding {
	return panicCallCheck(file)
}
