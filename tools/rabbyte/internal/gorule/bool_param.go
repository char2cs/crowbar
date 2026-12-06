package gorule

import (
	"go/ast"
	"slices"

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
		if carriesBool(paramType) {
			findings = append(findings, file.Finding(paramType.Pos(), boolParamRule, boolParamMessage))
		}
	}
	return findings
}

func carriesBool(expr ast.Expr) bool {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name == boolTypeName
	case *ast.Ellipsis:
		return carriesBool(typed.Elt)
	case *ast.ArrayType:
		return carriesBool(typed.Elt)
	case *ast.MapType:
		return carriesBool(typed.Key) || carriesBool(typed.Value)
	case *ast.FuncType:
		return slices.ContainsFunc(ParamTypes(typed.Params), carriesBool)
	}
	return false
}
