package lint

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"strings"
)

const (
	internalPath   = "github.com/char2cs/crowbar/api/internal"
	timePackage    = "time"
	sleepFunc      = "Sleep"
	waitQuiescent  = "WaitQuiescent"
	goSourceSuffix = ".go"
	importQuotes   = "\"`"
)

var (
	ErrInternalImport = errors.New("imports api/internal")
	ErrSleep          = errors.New("calls time.Sleep")
	ErrWaitQuiescent  = errors.New("references WaitQuiescent")
	ErrComment        = errors.New("contains a comment")
)

func Scan(
	fsys fs.FS,
) error {
	failures, err := scanTree(fsys)
	if err != nil {
		return fmt.Errorf("scan: %w", err)
	}
	return errors.Join(failures...)
}

func scanTree(
	fsys fs.FS,
) (
	failures []error,
	err error,
) {
	err = fs.WalkDir(fsys, ".", func(
		name string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || path.Ext(name) != goSourceSuffix {
			return nil
		}
		found, scanErr := scanPath(fsys, name)
		failures = append(failures, found...)
		return scanErr
	})
	return failures, err
}

func scanPath(
	fsys fs.FS,
	name string,
) (
	failures []error,
	err error,
) {
	source, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("scan %s: %w", name, err)
	}
	return scanFile(name, source)
}

func scanFile(
	name string,
	source []byte,
) (
	failures []error,
	err error,
) {
	file, err := parser.ParseFile(token.NewFileSet(), name, source, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("scan %s: %w", name, err)
	}
	failures = append(failures, importViolations(name, file)...)
	failures = append(failures, syntaxViolations(name, file)...)
	if len(file.Comments) > 0 {
		failures = append(failures, fmt.Errorf("%s: %w", name, ErrComment))
	}
	return failures, nil
}

func importViolations(
	name string,
	file *ast.File,
) (
	failures []error,
) {
	for _, spec := range file.Imports {
		if isInternalImport(strings.Trim(spec.Path.Value, importQuotes)) {
			failures = append(failures, fmt.Errorf("%s: %w", name, ErrInternalImport))
		}
	}
	return failures
}

func syntaxViolations(
	name string,
	file *ast.File,
) (
	failures []error,
) {
	ast.Inspect(file, func(node ast.Node) bool {
		if violation := forbiddenNode(node); violation != nil {
			failures = append(failures, fmt.Errorf("%s: %w", name, violation))
		}
		return true
	})
	return failures
}

func forbiddenNode(node ast.Node) error {
	if selector, ok := node.(*ast.SelectorExpr); ok && isTimeSleep(selector) {
		return ErrSleep
	}
	if ident, ok := node.(*ast.Ident); ok && ident.Name == waitQuiescent {
		return ErrWaitQuiescent
	}
	return nil
}

func isTimeSleep(selector *ast.SelectorExpr) bool {
	ident, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}
	return ident.Name == timePackage && selector.Sel.Name == sleepFunc
}

func isInternalImport(importPath string) bool {
	return importPath == internalPath || strings.HasPrefix(importPath, internalPath+"/")
}
