package assemble

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

const (
	genParsePrefix = "package alias\n\n"
	genAliasOpen   = "type (\n"
	genAliasDecl   = "\t%s = %s.%s\n"
	genAliasClose  = ")\n"
)

func Alias(
	owner string,
	unit string,
) (
	source string,
	err error,
) {
	file, err := parser.ParseFile(token.NewFileSet(), "", genParsePrefix+unit, parser.SkipObjectResolution)
	if err != nil {
		return "", fmt.Errorf("alias %s: parse: %w", owner, err)
	}
	names := genTypeNames(file)
	if len(names) == 0 {
		return "", nil
	}
	var builder strings.Builder
	builder.WriteString(genAliasOpen)
	for _, name := range names {
		fmt.Fprintf(&builder, genAliasDecl, name, owner, name)
	}
	builder.WriteString(genAliasClose)
	return builder.String(), nil
}

func genTypeNames(file *ast.File) (names []string) {
	for _, decl := range file.Decls {
		general, isGeneral := decl.(*ast.GenDecl)
		if isGeneral && general.Tok == token.TYPE {
			names = append(names, genExportedNames(general)...)
		}
	}
	slices.Sort(names)
	return names
}

func genExportedNames(general *ast.GenDecl) (names []string) {
	for _, spec := range general.Specs {
		typed, isType := spec.(*ast.TypeSpec)
		if isType && typed.Name.IsExported() {
			names = append(names, typed.Name.Name)
		}
	}
	return names
}
