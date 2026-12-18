package flow

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func Depth(file *source.File) []finding.Finding {
	return depthCheck(file)
}

func Else(file *source.File) []finding.Finding {
	return elseCheck(file)
}

func Condition(file *source.File) []finding.Finding {
	return conditionCheck(file)
}
