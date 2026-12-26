package decl

import (
	"go/ast"
	"path"
	"strconv"
	"strings"
)

const (
	goPrefix = "go-"
	goSuffix = ".go"
)

func ImportName(spec *ast.ImportSpec) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	value, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return ""
	}
	base := path.Base(withoutVersion(value))
	return strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(base, goPrefix), goSuffix), "-", "")
}

func withoutVersion(importPath string) string {
	parent, last := path.Split(strings.TrimSuffix(importPath, "/"))
	if !isMajorVersion(last) || parent == "" {
		return importPath
	}
	return strings.TrimSuffix(parent, "/")
}

func isMajorVersion(element string) bool {
	if len(element) < 2 || element[0] != 'v' {
		return false
	}
	for i := 1; i < len(element); i++ {
		if element[i] < '0' || element[i] > '9' {
			return false
		}
	}
	return true
}

func ImportPath(spec *ast.ImportSpec) string {
	value, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return ""
	}
	return value
}
