package goimport

import (
	"fmt"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const (
	goSuffix   = ".go"
	testSuffix = "_test.go"
)

func Scan(root string) (
	imports []Import,
	err error,
) {
	paths, err := walk.Files([]string{root}, walk.Suffix(goSuffix))
	if err != nil {
		return nil, err
	}
	for _, path := range paths {
		found, err := scanFile(root, path)
		if err != nil {
			return nil, err
		}
		imports = append(imports, found...)
	}
	return imports, nil
}

func scanFile(
	root string,
	path string,
) (
	imports []Import,
	err error,
) {
	fset := token.NewFileSet()
	tree, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	dir, err := filepath.Rel(root, filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("relative %s: %w", path, err)
	}
	for _, spec := range tree.Imports {
		value, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("import %s: %w", path, err)
		}
		imports = append(imports, Import{
			File: path,
			Line: fset.Position(spec.Pos()).Line,
			Dir:  filepath.ToSlash(dir),
			Path: value,
			Test: strings.HasSuffix(path, testSuffix),
		})
	}
	return imports, nil
}
