package gorule

import (
	"go/ast"
)

type Function struct {
	Type *ast.FuncType
	Body *ast.BlockStmt
}

func Functions(tree *ast.File) (functions []Function) {
	for _, declared := range FuncDecls(tree) {
		functions = append(functions, Function{Type: declared.Type, Body: declared.Body})
	}
	for _, literal := range Collect[*ast.FuncLit](tree) {
		functions = append(functions, Function{Type: literal.Type, Body: literal.Body})
	}
	return functions
}

func (function Function) HasNamedResults() bool {
	first := function.firstResult()
	return first != nil && len(first.Names) > 0
}

func (function Function) HasUnnamedResults() bool {
	first := function.firstResult()
	return first != nil && len(first.Names) == 0
}

func (function Function) firstResult() *ast.Field {
	results := function.Type.Results
	if results == nil || len(results.List) == 0 {
		return nil
	}
	return results.List[0]
}

func (function Function) OwnReturns() (returns []*ast.ReturnStmt) {
	if function.Body == nil {
		return nil
	}
	ast.Inspect(function.Body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			returns = append(returns, typed)
		}
		return true
	})
	return returns
}

func ParamTypes(list *ast.FieldList) (types []ast.Expr) {
	if list == nil {
		return nil
	}
	for _, field := range list.List {
		types = append(types, repeated(field)...)
	}
	return types
}

func repeated(field *ast.Field) (types []ast.Expr) {
	types = make([]ast.Expr, max(1, len(field.Names)))
	for index := range types {
		types[index] = field.Type
	}
	return types
}
