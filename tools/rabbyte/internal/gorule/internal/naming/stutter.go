package naming

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	stutterRule    = 23
	stutterMessage = "%s stutters with package %s; drop the prefix"
)

func stutterCheck(pkg *source.Package) (findings []finding.Finding) {
	if pkg.Name == decl.MainPackage || pkg.Name == "" {
		return nil
	}
	prefix := strings.ToUpper(pkg.Name[:1]) + pkg.Name[1:]
	for _, file := range pkg.Files {
		findings = append(findings, stutters(file, pkg.Name, prefix)...)
	}
	return findings
}

func stutters(
	file *source.File,
	packageName string,
	prefix string,
) (findings []finding.Finding) {
	if file.IsTest() {
		return nil
	}
	for _, name := range decl.ExportedNames(file.AST) {
		if name.Name != prefix && strings.HasPrefix(name.Name, prefix) {
			message := fmt.Sprintf(stutterMessage, name.Name, packageName)
			findings = append(findings, file.Finding(name.Pos(), stutterRule, message))
		}
	}
	return findings
}
