package gorule

import (
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	contextRule          = 25
	contextPackage       = "context"
	contextType          = "Context"
	contextParamMessage  = "context.Context must be the first parameter"
	contextFieldMessage  = "context.Context must not be stored in a struct"
	firstParameterNumber = 0
)

func Context(file *source.File) (findings []finding.Finding) {
	for _, function := range Functions(file.AST) {
		findings = append(findings, misplacedContexts(file, function)...)
	}
	for _, structure := range Collect[*ast.StructType](file.AST) {
		findings = append(findings, storedContexts(file, structure)...)
	}
	return findings
}

func misplacedContexts(
	file *source.File,
	function Function,
) (findings []finding.Finding) {
	for index, paramType := range ParamTypes(function.Type.Params) {
		if index > firstParameterNumber && isContext(paramType) {
			findings = append(findings, file.Finding(paramType.Pos(), contextRule, contextParamMessage))
		}
	}
	return findings
}

func storedContexts(
	file *source.File,
	structure *ast.StructType,
) (findings []finding.Finding) {
	for _, field := range structure.Fields.List {
		if isContext(field.Type) {
			findings = append(findings, file.Finding(field.Pos(), contextRule, contextFieldMessage))
		}
	}
	return findings
}

func isContext(expr ast.Expr) bool {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return qualified(selector, contextPackage, contextType)
}
