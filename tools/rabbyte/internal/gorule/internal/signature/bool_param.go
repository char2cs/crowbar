package signature

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature/internal/usage"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	boolParamRule    = 33
	boolTypeName     = "bool"
	boolParamMessage = "no boolean flag parameters; split into two functions"
)

func BoolParams(packages []*source.Package) (
	findings []finding.Finding,
	err error,
) {
	flagged := flaggedFiles(packages)
	dictated, err := usage.Dictated(pathsOf(flagged))
	if err != nil {
		return nil, fmt.Errorf("outside signatures: %w", err)
	}
	for _, file := range flagged {
		found, err := undictated(file, dictated)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return findings, nil
}

func flaggedFiles(packages []*source.Package) (flagged []*source.File) {
	for _, pkg := range packages {
		flagged = append(flagged, pkg.Files...)
	}
	return slices.DeleteFunc(flagged, hasNoBoolParam)
}

func hasNoBoolParam(file *source.File) bool {
	return len(boolParamsOf(file.AST)) == 0
}

func pathsOf(files []*source.File) (paths []string) {
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	return paths
}

func undictated(
	file *source.File,
	dictated map[usage.Position]struct{},
) (
	findings []finding.Finding,
	err error,
) {
	path, err := filepath.Abs(file.Path)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", file.Path, err)
	}
	for _, param := range boolParamsOf(file.AST) {
		position := usage.Position{Path: path, Offset: file.Fset.Position(param.Pos()).Offset}
		if _, outside := dictated[position]; !outside {
			findings = append(findings, file.Finding(param.Pos(), boolParamRule, boolParamMessage))
		}
	}
	return findings, nil
}

func boolParamsOf(tree *ast.File) (params []ast.Expr) {
	for _, function := range decl.Functions(tree) {
		params = append(params, boolParams(function.Type)...)
	}
	for _, method := range interfaceMethods(tree) {
		params = append(params, boolParams(method)...)
	}
	return params
}

func interfaceMethods(tree *ast.File) (methods []*ast.FuncType) {
	for _, contract := range decl.Collect[*ast.InterfaceType](tree) {
		methods = append(methods, methodTypes(contract)...)
	}
	return methods
}

func boolParams(signature *ast.FuncType) (params []ast.Expr) {
	for _, paramType := range decl.ParamTypes(signature.Params) {
		if carriesBool(paramType) {
			params = append(params, paramType)
		}
	}
	return params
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
