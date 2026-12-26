package design

import (
	"fmt"
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design/internal/contract"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	bigInterfaceRule    = 28
	maxInterfaceMethods = 12
	bigInterfaceMessage = "%s declares %d methods; interfaces stay at 12 or fewer"
)

func bigInterfaceCheck(pkg *source.Package) (findings []finding.Finding) {
	for _, file := range pkg.Files {
		findings = append(findings, oversizedIn(file, pkg)...)
	}
	return findings
}

func oversizedIn(
	file *source.File,
	pkg *source.Package,
) (findings []finding.Finding) {
	for _, spec := range decl.TypeSpecs(file.AST) {
		findings = append(findings, oversized(file, pkg, spec)...)
	}
	return findings
}

func oversized(
	file *source.File,
	pkg *source.Package,
	spec *ast.TypeSpec,
) []finding.Finding {
	count := contract.Count(pkg, file, spec)
	if count <= maxInterfaceMethods {
		return nil
	}
	message := fmt.Sprintf(bigInterfaceMessage, spec.Name.Name, count)
	return []finding.Finding{file.Finding(spec.Pos(), bigInterfaceRule, message)}
}
