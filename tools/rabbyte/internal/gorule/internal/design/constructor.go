package design

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	constructorRule    = 12
	constructorPrefix  = "New"
	constructorMessage = "%s returns a struct without state; use a package-level function"
)

func constructorCheck(pkg *source.Package) (findings []finding.Finding) {
	stateless := statelessStructs(pkg)
	for _, file := range pkg.Files {
		findings = append(findings, statelessConstructors(file, stateless)...)
	}
	return findings
}

func statelessStructs(pkg *source.Package) (names []string) {
	for _, file := range pkg.Files {
		names = append(names, emptyStructNames(file)...)
	}
	return names
}

func emptyStructNames(file *source.File) (names []string) {
	for _, spec := range decl.TypeSpecs(file.AST) {
		if isEmptyStruct(spec.Type) {
			names = append(names, spec.Name.Name)
		}
	}
	return names
}

func isEmptyStruct(expr ast.Expr) bool {
	structure, ok := expr.(*ast.StructType)
	return ok && len(structure.Fields.List) == 0
}

func statelessConstructors(
	file *source.File,
	stateless []string,
) (findings []finding.Finding) {
	for _, function := range decl.FuncDecls(file.AST) {
		if returnsStateless(function, stateless) {
			message := fmt.Sprintf(constructorMessage, function.Name.Name)
			findings = append(findings, file.Finding(function.Pos(), constructorRule, message))
		}
	}
	return findings
}

func returnsStateless(
	function *ast.FuncDecl,
	stateless []string,
) bool {
	isConstructor := function.Recv == nil && strings.HasPrefix(function.Name.Name, constructorPrefix)
	results := decl.ParamTypes(function.Type.Results)
	if !isConstructor || len(results) == 0 {
		return false
	}
	return slices.Contains(stateless, decl.TypeName(results[0]))
}
