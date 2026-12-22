package dictated

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

type candidate struct {
	pkg  *source.Package
	file *source.File
	decl *ast.FuncDecl
}

func Position(
	fset *token.FileSet,
	pos token.Pos,
) token.Position {
	position := fset.Position(pos)
	position.Filename = absolute(position.Filename)
	position.Offset = 0
	return position
}

func absolute(path string) string {
	resolved, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return resolved
}

func candidatesOf(checked []*source.Package) (candidates map[string]candidate) {
	values := map[string]bool{}
	var all []candidate
	for _, pkg := range checked {
		for _, file := range pkg.Files {
			collectValueNames(file.AST, values)
			all = append(all, boolDecls(pkg, file)...)
		}
	}
	candidates = map[string]candidate{}
	for _, found := range all {
		if values[found.decl.Name.Name] {
			candidates[Position(found.file.Fset, found.decl.Name.Pos()).String()] = found
		}
	}
	return candidates
}

func boolDecls(
	pkg *source.Package,
	file *source.File,
) (found []candidate) {
	for _, function := range decl.FuncDecls(file.AST) {
		isPlain := function.Type.TypeParams == nil
		if isPlain && slices.ContainsFunc(decl.ParamTypes(function.Type.Params), isBool) {
			found = append(found, candidate{pkg: pkg, file: file, decl: function})
		}
	}
	return found
}

func isBool(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == "bool"
}

func collectValueNames(
	tree *ast.File,
	names map[string]bool,
) {
	ast.Inspect(tree, func(node ast.Node) bool {
		for _, value := range valuesOf(node) {
			addName(names, value)
		}
		return true
	})
}

func addName(
	names map[string]bool,
	value ast.Expr,
) {
	if ident := nameOf(value); ident != nil {
		names[ident.Name] = true
	}
}

func valuesOf(node ast.Node) (values []ast.Expr) {
	switch typed := node.(type) {
	case *ast.AssignStmt:
		return typed.Rhs
	case *ast.CompositeLit:
		for _, element := range typed.Elts {
			values = append(values, unkeyed(element))
		}
	}
	return values
}

func unkeyed(element ast.Expr) ast.Expr {
	if pair, ok := element.(*ast.KeyValueExpr); ok {
		return pair.Value
	}
	return element
}

func nameOf(expr ast.Expr) *ast.Ident {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return typed
	case *ast.SelectorExpr:
		return typed.Sel
	}
	return nil
}

func reach(
	found candidate,
	checked []*source.Package,
) (dirs map[string]bool) {
	dirs = map[string]bool{absolute(found.pkg.Dir): true}
	if found.decl.Name.IsExported() {
		follow(dirs, found.pkg.ImportPath, checked)
	}
	return dirs
}

func follow(
	dirs map[string]bool,
	path string,
	checked []*source.Package,
) {
	for _, importer := range importers(checked, path) {
		dir := absolute(importer.Dir)
		if dirs[dir] {
			continue
		}
		dirs[dir] = true
		follow(dirs, importer.ImportPath, checked)
	}
}

func importers(
	checked []*source.Package,
	path string,
) (found []*source.Package) {
	quoted := strconv.Quote(path)
	for _, pkg := range checked {
		if slices.ContainsFunc(pkg.Files, func(file *source.File) bool { return imports(file, quoted) }) {
			found = append(found, pkg)
		}
	}
	return found
}

func imports(
	file *source.File,
	quoted string,
) bool {
	return slices.ContainsFunc(file.AST.Imports, func(spec *ast.ImportSpec) bool { return spec.Path.Value == quoted })
}

func moduleRoot(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil || dir == filepath.Dir(dir) {
		return dir
	}
	return moduleRoot(filepath.Dir(dir))
}
