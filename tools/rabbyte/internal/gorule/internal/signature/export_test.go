package signature

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func Params(file *source.File) []finding.Finding {
	return paramsCheck(file)
}

func NamedReturn(file *source.File) []finding.Finding {
	return namedReturnCheck(file)
}

func BoolParam(file *source.File) []finding.Finding {
	return boolParamCheck(file, nil)
}

func Context(file *source.File) []finding.Finding {
	return contextCheck(file)
}
