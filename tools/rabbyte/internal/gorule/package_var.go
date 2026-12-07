package gorule

import (
	"fmt"
	"go/ast"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	packageVarRule    = 24
	blankName         = "_"
	packageVarMessage = "package-level var %s is mutable state; only errors.New, fmt.Errorf and problem.New sentinels, or Err re-exports of another package's sentinel, are allowed"
)

func PackageVar(file *source.File) (findings []finding.Finding) {
	for _, spec := range VarSpecs(file.AST) {
		if !isSentinel(spec) {
			findings = append(findings, varFindings(file, spec)...)
		}
	}
	return findings
}

func varFindings(
	file *source.File,
	spec *ast.ValueSpec,
) (findings []finding.Finding) {
	for _, name := range spec.Names {
		if name.Name != blankName {
			findings = append(findings, file.Finding(name.Pos(), packageVarRule, fmt.Sprintf(packageVarMessage, name.Name)))
		}
	}
	return findings
}

func isSentinel(spec *ast.ValueSpec) bool {
	if len(spec.Values) != len(spec.Names) {
		return false
	}
	for index, value := range spec.Values {
		if !isErrorConstructor(value) && !isSentinelReexport(spec.Names[index], value) {
			return false
		}
	}
	return true
}

func isSentinelReexport(name *ast.Ident, expr ast.Expr) bool {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	_, qualifiedByPackage := selector.X.(*ast.Ident)
	return qualifiedByPackage && strings.HasPrefix(name.Name, sentinelPrefix) && strings.HasPrefix(selector.Sel.Name, sentinelPrefix)
}

func isErrorConstructor(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	standard := qualified(selector, "errors", "New") || qualified(selector, "fmt", "Errorf")
	return standard || qualified(selector, "problem", "New")
}

func qualified(
	selector *ast.SelectorExpr,
	packageName string,
	name string,
) bool {
	ident, ok := selector.X.(*ast.Ident)
	return ok && ident.Name == packageName && selector.Sel.Name == name
}
