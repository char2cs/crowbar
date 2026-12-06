package gorule

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	boolParamRule    = 33
	boolTypeName     = "bool"
	boolParamMessage = "no boolean flag parameters; split into two functions"
)

func BoolParam(file *source.File) (findings []finding.Finding) {
	for _, function := range Functions(file.AST) {
		findings = append(findings, boolParams(file, function)...)
	}
	return findings
}

func boolParams(
	file *source.File,
	function Function,
) (findings []finding.Finding) {
	for _, paramType := range ParamTypes(function.Type.Params) {
		if TypeName(paramType) == boolTypeName {
			findings = append(findings, file.Finding(paramType.Pos(), boolParamRule, boolParamMessage))
		}
	}
	return findings
}
