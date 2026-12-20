package layout

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	typeFileRule     = 8
	extraTypeMessage = "one type per file; move %s to its own file"
	typeNameMessage  = "file must be named %s.go after its type %s"
	aliasFileStem    = "aliases"
	aliasMessage     = "aliases.go holds only type aliases and const/var re-exports; move %s out"
	aliasDeclName    = "declaration"
	knownOS          = "aix android darwin dragonfly freebsd hurd illumos ios js linux nacl netbsd openbsd plan9 solaris wasip1 windows zos"
	knownArch        = "386 amd64 amd64p32 arm armbe arm64 arm64be loong64 mips mipsle mips64 mips64le mips64p32 mips64p32le ppc ppc64 ppc64le riscv riscv64 s390 s390x sparc sparc64 wasm"
)

func typeFileCheck(file *source.File) []finding.Finding {
	if file.IsTest() {
		return nil
	}
	if file.Stem() == aliasFileStem {
		return aliasFileFindings(file)
	}
	specs := decl.TypeSpecs(file.AST)
	if len(specs) == 0 {
		return nil
	}
	if len(specs) > 1 {
		return extraTypes(file, specs[1:])
	}
	expected := snake(specs[0].Name.Name)
	if trimBuildSuffix(file.Stem()) == expected {
		return nil
	}
	message := fmt.Sprintf(typeNameMessage, expected, specs[0].Name.Name)
	return []finding.Finding{file.Finding(specs[0].Pos(), typeFileRule, message)}
}

func extraTypes(
	file *source.File,
	extras []*ast.TypeSpec,
) (findings []finding.Finding) {
	for _, extra := range extras {
		message := fmt.Sprintf(extraTypeMessage, extra.Name.Name)
		findings = append(findings, file.Finding(extra.Pos(), typeFileRule, message))
	}
	return findings
}

func trimBuildSuffix(stem string) string {
	trimmed := trimSuffixOf(stem, knownArch)
	if trimmed != stem {
		return trimSuffixOf(trimmed, knownOS)
	}
	return trimSuffixOf(stem, knownOS)
}

func trimSuffixOf(
	stem string,
	names string,
) string {
	for _, name := range strings.Fields(names) {
		if trimmed, found := strings.CutSuffix(stem, "_"+name); found && trimmed != "" {
			return trimmed
		}
	}
	return stem
}

func aliasFileFindings(file *source.File) (findings []finding.Finding) {
	for _, declaration := range file.AST.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if ok && general.Tok == token.IMPORT {
			continue
		}
		if !ok {
			findings = append(findings, aliasFinding(file, declaration.Pos(), aliasDeclName))
			continue
		}
		findings = append(findings, foreignSpecs(file, general)...)
	}
	return findings
}

func foreignSpecs(
	file *source.File,
	general *ast.GenDecl,
) (findings []finding.Finding) {
	for _, spec := range general.Specs {
		if !isReexport(spec) {
			findings = append(findings, aliasFinding(file, spec.Pos(), specName(spec)))
		}
	}
	return findings
}

func isReexport(spec ast.Spec) bool {
	switch typed := spec.(type) {
	case *ast.TypeSpec:
		return typed.Assign.IsValid()
	case *ast.ValueSpec:
		return len(typed.Values) > 0 && !slices.ContainsFunc(typed.Values, isNotSelector)
	}
	return false
}

func isNotSelector(expr ast.Expr) bool {
	_, qualified := expr.(*ast.SelectorExpr)
	return !qualified
}

func specName(spec ast.Spec) string {
	switch typed := spec.(type) {
	case *ast.TypeSpec:
		return typed.Name.Name
	case *ast.ValueSpec:
		return typed.Names[0].Name
	}
	return aliasDeclName
}

func aliasFinding(
	file *source.File,
	pos token.Pos,
	name string,
) finding.Finding {
	return file.Finding(pos, typeFileRule, fmt.Sprintf(aliasMessage, name))
}
