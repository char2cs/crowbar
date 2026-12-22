package signature

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature/internal/dictated"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	boolParamRule    = 33
	boolTypeName     = "bool"
	boolParamMessage = "no boolean flag parameters; split into two functions"
)

func BoolParams(packages []*source.Package) (findings []finding.Finding) {
	excused := dictated.Params(packages)
	for _, pkg := range packages {
		for _, file := range pkg.Files {
			findings = append(findings, boolParamCheck(file, excused)...)
		}
	}
	return findings
}

func boolParamCheck(
	file *source.File,
	excused map[token.Position]struct{},
) (findings []finding.Finding) {
	for _, function := range decl.Functions(file.AST) {
		findings = append(findings, boolParams(file, function.Type, excused)...)
	}
	for _, method := range interfaceMethods(file.AST) {
		findings = append(findings, boolParams(file, method, excused)...)
	}
	return findings
}

func interfaceMethods(tree *ast.File) (methods []*ast.FuncType) {
	for _, contract := range decl.Collect[*ast.InterfaceType](tree) {
		methods = append(methods, methodTypes(contract)...)
	}
	return methods
}

func boolParams(
	file *source.File,
	signature *ast.FuncType,
	excused map[token.Position]struct{},
) (findings []finding.Finding) {
	for _, paramType := range decl.ParamTypes(signature.Params) {
		_, isExcused := excused[dictated.Position(file.Fset, paramType.Pos())]
		if carriesBool(paramType) && !isExcused {
			findings = append(findings, file.Finding(paramType.Pos(), boolParamRule, boolParamMessage))
		}
	}
	return findings
}

func carriesBool(expr ast.Expr) bool {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name == boolTypeName
	case *ast.StarExpr:
		return carriesBool(typed.X)
	case *ast.ChanType:
		return carriesBool(typed.Value)
	case *ast.Ellipsis:
		return carriesBool(typed.Elt)
	case *ast.ArrayType:
		return carriesBool(typed.Elt)
	case *ast.MapType:
		return carriesBool(typed.Key) || carriesBool(typed.Value)
	case *ast.FuncType:
		return slices.ContainsFunc(decl.ParamTypes(typed.Params), carriesBool)
	}
	return false
}

func methodTypes(contract *ast.InterfaceType) (methods []*ast.FuncType) {
	for _, field := range contract.Methods.List {
		if method, ok := field.Type.(*ast.FuncType); ok {
			methods = append(methods, method)
		}
	}
	return methods
}
