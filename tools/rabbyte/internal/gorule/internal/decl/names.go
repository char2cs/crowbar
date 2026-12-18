package decl

import "go/ast"

const (
	MainPackage    = "main"
	SentinelPrefix = "Err"
)

func Qualified(
	selector *ast.SelectorExpr,
	packageName string,
	name string,
) bool {
	ident, ok := selector.X.(*ast.Ident)
	return ok && ident.Name == packageName && selector.Sel.Name == name
}
