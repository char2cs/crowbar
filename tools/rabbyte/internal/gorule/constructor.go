package gorule

import (
	"fmt"
	"go/ast"
	"maps"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	constructorRule    = 12
	constructorPrefix  = "New"
	constructorMessage = "%s returns a struct without state; use a package-level function"
)

func Constructor(pkg *source.Package) (findings []finding.Finding) {
	stateless := statelessStructs(pkg)
	for _, file := range pkg.Files {
		findings = append(findings, statelessConstructors(file, stateless)...)
	}
	return findings
}

func statelessStructs(pkg *source.Package) (names map[string]bool) {
	names = make(map[string]bool)
	for _, file := range pkg.Files {
		maps.Copy(names, structStates(file))
	}
	return names
}

func structStates(file *source.File) (names map[string]bool) {
	names = make(map[string]bool)
	for _, spec := range TypeSpecs(file.AST) {
		names[spec.Name.Name] = isEmptyStruct(spec.Type)
	}
	return names
}

func isEmptyStruct(expr ast.Expr) bool {
	structure, ok := expr.(*ast.StructType)
	return ok && len(structure.Fields.List) == 0
}

func statelessConstructors(
	file *source.File,
	stateless map[string]bool,
) (findings []finding.Finding) {
	for _, function := range FuncDecls(file.AST) {
		if returnsStateless(function, stateless) {
			message := fmt.Sprintf(constructorMessage, function.Name.Name)
			findings = append(findings, file.Finding(function.Pos(), constructorRule, message))
		}
	}
	return findings
}

func returnsStateless(
	function *ast.FuncDecl,
	stateless map[string]bool,
) bool {
	isConstructor := function.Recv == nil && strings.HasPrefix(function.Name.Name, constructorPrefix)
	results := ParamTypes(function.Type.Results)
	if !isConstructor || len(results) == 0 {
		return false
	}
	return stateless[TypeName(results[0])]
}
