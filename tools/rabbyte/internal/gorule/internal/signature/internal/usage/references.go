package usage

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const testdataDir = "testdata"

type references map[string]map[string]struct{}

func (named references) reach(
	declaredIn string,
	name *ast.Ident,
) bool {
	dirs := named[name.Name]
	if name.IsExported() {
		return len(dirs) > 0
	}
	_, mentioned := dirs[filepath.Dir(declaredIn)]
	return mentioned
}

func uncheckedReferences(
	owner module,
	loaded []*packages.Package,
) (
	named references,
	err error,
) {
	checked := map[string]struct{}{}
	for _, pkg := range loaded {
		markChecked(checked, pkg.CompiledGoFiles)
	}
	paths, err := walk.GoFiles([]string{owner.dir})
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	named = references{}
	for _, path := range paths {
		if _, done := checked[path]; done {
			continue
		}
		err = named.read(owner, path)
		if err != nil {
			return nil, err
		}
	}
	return named, nil
}

func markChecked(
	checked map[string]struct{},
	paths []string,
) {
	for _, path := range paths {
		checked[path] = struct{}{}
	}
}

func (named references) read(
	owner module,
	path string,
) error {
	dir, _, err := moduleDir(filepath.Dir(path))
	if err != nil {
		return err
	}
	relative := strings.TrimPrefix(path, owner.dir)
	testdata := slices.Contains(strings.Split(relative, string(filepath.Separator)), testdataDir)
	if dir != owner.dir || testdata {
		return nil
	}
	tree, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	ast.Inspect(tree, named.visitor(filepath.Dir(path)))
	return nil
}

func (named references) visitor(dir string) func(node ast.Node) bool {
	declared := map[*ast.Ident]struct{}{}
	return func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			declared[typed.Name] = struct{}{}
		case *ast.Ident:
			named.mention(typed, dir, declared)
		}
		return true
	}
}

func (named references) mention(
	ident *ast.Ident,
	dir string,
	declared map[*ast.Ident]struct{},
) {
	if _, own := declared[ident]; own {
		return
	}
	if named[ident.Name] == nil {
		named[ident.Name] = map[string]struct{}{}
	}
	named[ident.Name][dir] = struct{}{}
}
