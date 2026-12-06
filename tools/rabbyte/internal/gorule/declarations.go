package gorule

import (
	"go/ast"
	"go/token"
	"slices"
)

func TypeSpecs(tree *ast.File) []*ast.TypeSpec {
	return specsOf[*ast.TypeSpec](tree, token.TYPE)
}

func VarSpecs(tree *ast.File) []*ast.ValueSpec {
	return specsOf[*ast.ValueSpec](tree, token.VAR)
}

func ConstSpecs(tree *ast.File) []*ast.ValueSpec {
	return specsOf[*ast.ValueSpec](tree, token.CONST)
}

func FuncDecls(tree *ast.File) (funcs []*ast.FuncDecl) {
	for _, decl := range tree.Decls {
		function, ok := decl.(*ast.FuncDecl)
		if ok {
			funcs = append(funcs, function)
		}
	}
	return funcs
}

func ExportedNames(tree *ast.File) []*ast.Ident {
	names := typeNames(tree)
	names = append(names, valueNames(VarSpecs(tree))...)
	names = append(names, valueNames(ConstSpecs(tree))...)
	names = append(names, funcNames(tree)...)
	return slices.DeleteFunc(names, isUnexported)
}

func TypeName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return TypeName(typed.X)
	case *ast.Ident:
		return typed.Name
	}
	return ""
}

func isUnexported(ident *ast.Ident) bool {
	return !ident.IsExported()
}

func typeNames(tree *ast.File) (names []*ast.Ident) {
	for _, spec := range TypeSpecs(tree) {
		names = append(names, spec.Name)
	}
	return names
}

func valueNames(specs []*ast.ValueSpec) (names []*ast.Ident) {
	for _, spec := range specs {
		names = append(names, spec.Names...)
	}
	return names
}

func funcNames(tree *ast.File) (names []*ast.Ident) {
	for _, function := range FuncDecls(tree) {
		if function.Recv == nil {
			names = append(names, function.Name)
		}
	}
	return names
}

func specsOf[T ast.Spec](
	tree *ast.File,
	tok token.Token,
) (specs []T) {
	for _, decl := range tree.Decls {
		specs = append(specs, declSpecs[T](decl, tok)...)
	}
	return specs
}

func declSpecs[T ast.Spec](
	decl ast.Decl,
	tok token.Token,
) (specs []T) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != tok {
		return nil
	}
	for _, spec := range gen.Specs {
		typed, matches := spec.(T)
		if matches {
			specs = append(specs, typed)
		}
	}
	return specs
}
