package decl

import (
	"go/ast"
	"path"
	"regexp"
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
	if !versionElement().MatchString(last) || parent == "" {
		return importPath
	}
	return strings.TrimSuffix(parent, "/")
}

func versionElement() *regexp.Regexp {
	return regexp.MustCompile(`^v[0-9]+$`)
}

func ImportPath(spec *ast.ImportSpec) string {
	value, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return ""
	}
	return value
}
