package dictated

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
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

func absolute(name string) string {
	resolved, err := filepath.Abs(name)
	if err != nil {
		return name
	}
	return resolved
}

func candidatesOf(checked []*source.Package) (candidates map[string]candidate) {
	values := map[string]struct{}{}
	var all []candidate
	for _, pkg := range checked {
		for _, file := range pkg.Files {
			collectValueNames(file.AST, values)
			all = append(all, boolDecls(pkg, file)...)
		}
	}
	candidates = map[string]candidate{}
	for _, found := range all {
		if _, isValue := values[found.decl.Name.Name]; isValue {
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
	names map[string]struct{},
) {
	ast.Inspect(tree, func(node ast.Node) bool {
		for _, value := range valuesOf(node) {
			addName(names, value)
		}
		return true
	})
}

func addName(
	names map[string]struct{},
	value ast.Expr,
) {
	if ident := nameOf(value); ident != nil {
		names[ident.Name] = struct{}{}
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

func reaches(
	candidates map[string]candidate,
	checked []*source.Package,
) (reached map[string]map[string]struct{}) {
	importers, err := importGraph(checked)
	reached = map[string]map[string]struct{}{}
	for name, found := range candidates {
		dir := absolute(found.pkg.Dir)
		isExported := found.decl.Name.IsExported()
		isUntraceable := err != nil || importPathOf(dir) == ""
		if isExported && isUntraceable {
			continue
		}
		reached[name] = map[string]struct{}{dir: {}}
		if isExported {
			follow(reached[name], dir, importers)
		}
	}
	return reached
}

func importGraph(checked []*source.Package) (
	importers map[string][]string,
	err error,
) {
	var roots []string
	for _, pkg := range checked {
		roots = append(roots, moduleRoot(absolute(pkg.Dir)))
	}
	slices.Sort(roots)
	files, err := walk.GoFiles(slices.Compact(roots))
	if err != nil {
		return nil, fmt.Errorf("walk modules: %w", err)
	}
	importers = map[string][]string{}
	for _, file := range files {
		if err := addImports(importers, file); err != nil {
			return nil, err
		}
	}
	return importers, nil
}

func addImports(
	importers map[string][]string,
	file string,
) (err error) {
	tree, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	if err != nil {
		return fmt.Errorf("parse imports: %w", err)
	}
	for _, spec := range tree.Imports {
		imported, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return fmt.Errorf("unquote import in %s: %w", file, err)
		}
		importers[imported] = append(importers[imported], filepath.Dir(file))
	}
	return nil
}

func follow(
	dirs map[string]struct{},
	dir string,
	importers map[string][]string,
) {
	for _, importer := range importers[importPathOf(dir)] {
		if _, isFollowed := dirs[importer]; isFollowed {
			continue
		}
		dirs[importer] = struct{}{}
		follow(dirs, importer, importers)
	}
}

func importPathOf(dir string) string {
	root := moduleRoot(dir)
	module, moduleErr := gomod.Module(root)
	relative, relativeErr := filepath.Rel(root, dir)
	isBlock := module == "("
	if isBlock || errors.Join(moduleErr, relativeErr) != nil {
		return ""
	}
	return path.Join(module, filepath.ToSlash(relative))
}

func moduleRoot(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil || dir == filepath.Dir(dir) {
		return dir
	}
	return moduleRoot(filepath.Dir(dir))
}
