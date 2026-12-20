package source

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

const (
	goSuffix   = ".go"
	testSuffix = "_test.go"
	testsTree  = "tests"
)

type File struct {
	Path  string
	Fset  *token.FileSet
	AST   *ast.File
	Lines int
}

func Parse(
	path string,
	src []byte,
) (
	file *File,
	err error,
) {
	fset := token.NewFileSet()
	tree, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &File{Path: path, Fset: fset, AST: tree, Lines: countNonBlank(src)}, nil
}

func countNonBlank(src []byte) (count int) {
	for line := range bytes.Lines(src) {
		if len(bytes.TrimSpace(line)) > 0 {
			count++
		}
	}
	return count
}

func (file *File) Line(pos token.Pos) int {
	return file.Fset.Position(pos).Line
}

func (file *File) Finding(
	pos token.Pos,
	rule int,
	message string,
) finding.Finding {
	return finding.Finding{Path: file.Path, Line: file.Line(pos), Rule: rule, Message: message}
}

func (file *File) IsTest() bool {
	return strings.HasSuffix(file.Path, testSuffix) || slices.Contains(strings.Split(filepath.ToSlash(filepath.Dir(file.Path)), "/"), testsTree)
}

func (file *File) Stem() string {
	return strings.TrimSuffix(filepath.Base(file.Path), goSuffix)
}
