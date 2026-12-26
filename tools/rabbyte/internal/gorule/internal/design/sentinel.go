package design

import (
	"fmt"
	"go/ast"
	"maps"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	sentinelRule    = 9
	errorSuffix     = "Error"
	sentinelMessage = "%s must live in the file of %s"
)

func sentinelCheck(pkg *source.Package) (findings []finding.Finding) {
	errorTypes := errorTypeFiles(pkg)
	for _, file := range pkg.Files {
		findings = append(findings, misplacedSentinels(file, errorTypes)...)
	}
	return findings
}

func errorTypeFiles(pkg *source.Package) (files map[string]string) {
	files = make(map[string]string)
	for _, file := range pkg.Files {
		maps.Copy(files, errorTypesIn(file))
	}
	return files
}

func errorTypesIn(file *source.File) (files map[string]string) {
	files = make(map[string]string)
	for _, spec := range decl.TypeSpecs(file.AST) {
		stem, ok := strings.CutSuffix(spec.Name.Name, errorSuffix)
		if ok && stem != "" {
			files[stem] = file.Path
		}
	}
	return files
}

func misplacedSentinels(
	file *source.File,
	errorTypes map[string]string,
) (findings []finding.Finding) {
	for _, spec := range decl.VarSpecs(file.AST) {
		findings = append(findings, misplacedNames(file, spec.Names, errorTypes)...)
	}
	return findings
}

func misplacedNames(
	file *source.File,
	names []*ast.Ident,
	errorTypes map[string]string,
) (findings []finding.Finding) {
	for _, name := range names {
		stem, ok := strings.CutPrefix(name.Name, decl.SentinelPrefix)
		home, hasType := errorTypes[stem]
		elsewhere := hasType && home != file.Path
		if ok && elsewhere {
			message := fmt.Sprintf(sentinelMessage, name.Name, stem+errorSuffix)
			findings = append(findings, file.Finding(name.Pos(), sentinelRule, message))
		}
	}
	return findings
}
