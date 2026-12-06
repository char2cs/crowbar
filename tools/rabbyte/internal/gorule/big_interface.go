package gorule

import (
	"fmt"
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	bigInterfaceRule    = 28
	maxInterfaceMethods = 3
	bigInterfaceMessage = "%s declares %d methods; interfaces stay at 3 or fewer"
)

func BigInterface(file *source.File) (findings []finding.Finding) {
	for _, spec := range TypeSpecs(file.AST) {
		contract, ok := spec.Type.(*ast.InterfaceType)
		if ok {
			findings = append(findings, oversized(file, spec, contract)...)
		}
	}
	return findings
}

func oversized(
	file *source.File,
	spec *ast.TypeSpec,
	contract *ast.InterfaceType,
) []finding.Finding {
	count := methodCount(contract)
	if count <= maxInterfaceMethods {
		return nil
	}
	message := fmt.Sprintf(bigInterfaceMessage, spec.Name.Name, count)
	return []finding.Finding{file.Finding(spec.Pos(), bigInterfaceRule, message)}
}

func methodCount(contract *ast.InterfaceType) (count int) {
	for _, field := range contract.Methods.List {
		if _, ok := field.Type.(*ast.FuncType); ok {
			count++
		}
	}
	return count
}
