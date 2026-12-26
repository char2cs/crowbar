package signature

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	namedReturnRule    = 4
	nakedReturnMessage = "naked return; return the values explicitly"
	localReturnMessage = "returns a local declared in the body; use a named return"
	makeBuiltin        = "make"
	newBuiltin         = "new"
)

func namedReturnCheck(file *source.File) (findings []finding.Finding) {
	for _, function := range decl.Functions(file.AST) {
		findings = append(findings, nakedReturns(file, function)...)
		findings = append(findings, localReturns(file, function)...)
	}
	return findings
}

func nakedReturns(
	file *source.File,
	function decl.Function,
) (findings []finding.Finding) {
	if !function.HasNamedResults() {
		return nil
	}
	for _, statement := range function.OwnReturns() {
		if len(statement.Results) == 0 {
			findings = append(findings, file.Finding(statement.Pos(), namedReturnRule, nakedReturnMessage))
		}
	}
	return findings
}

func localReturns(
	file *source.File,
	function decl.Function,
) []finding.Finding {
	if !function.HasUnnamedResults() {
		return nil
	}
	last := lastReturn(function.Body)
	if last == nil || !returnsAny(last, zeroDeclared(function.Body)) {
		return nil
	}
	return []finding.Finding{file.Finding(last.Pos(), namedReturnRule, localReturnMessage)}
}

func lastReturn(body *ast.BlockStmt) *ast.ReturnStmt {
	if body == nil || len(body.List) == 0 {
		return nil
	}
	last, _ := body.List[len(body.List)-1].(*ast.ReturnStmt)
	return last
}

func returnsAny(
	statement *ast.ReturnStmt,
	names []string,
) bool {
	for _, result := range statement.Results {
		ident, ok := result.(*ast.Ident)
		if ok && slices.Contains(names, ident.Name) {
			return true
		}
	}
	return false
}

func zeroDeclared(body *ast.BlockStmt) (names []string) {
	for _, statement := range body.List {
		names = append(names, declaredZeros(statement)...)
	}
	return names
}

func declaredZeros(statement ast.Stmt) []string {
	switch typed := statement.(type) {
	case *ast.DeclStmt:
		return varWithoutValue(typed)
	case *ast.AssignStmt:
		return definedZero(typed)
	}
	return nil
}

func varWithoutValue(statement *ast.DeclStmt) (names []string) {
	gen, ok := statement.Decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR {
		return nil
	}
	for _, spec := range gen.Specs {
		value, isValue := spec.(*ast.ValueSpec)
		if isValue && len(value.Values) == 0 {
			names = append(names, identNames(value.Names)...)
		}
	}
	return names
}

func definedZero(statement *ast.AssignStmt) (names []string) {
	if statement.Tok != token.DEFINE || len(statement.Lhs) != len(statement.Rhs) {
		return nil
	}
	for index, value := range statement.Rhs {
		ident, ok := statement.Lhs[index].(*ast.Ident)
		if ok && isZeroValue(value) {
			names = append(names, ident.Name)
		}
	}
	return names
}

func identNames(idents []*ast.Ident) (names []string) {
	for _, ident := range idents {
		names = append(names, ident.Name)
	}
	return names
}

func isZeroValue(expr ast.Expr) bool {
	switch typed := expr.(type) {
	case *ast.BasicLit, *ast.CompositeLit:
		return true
	case *ast.UnaryExpr:
		return typed.Op == token.AND && isZeroValue(typed.X)
	case *ast.CallExpr:
		return isBuiltinAllocation(typed)
	}
	return false
}

func isBuiltinAllocation(call *ast.CallExpr) bool {
	ident, ok := call.Fun.(*ast.Ident)
	return ok && (ident.Name == makeBuiltin || ident.Name == newBuiltin)
}
