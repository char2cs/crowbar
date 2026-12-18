package design

import (
	"fmt"
	"go/ast"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	bigInterfaceRule    = 28
	maxInterfaceMethods = 3
	bigInterfaceMessage = "%s declares %d methods; interfaces stay at 3 or fewer"
)

func bigInterfaceCheck(pkg *source.Package) (findings []finding.Finding) {
	contracts := packageInterfaces(pkg)
	for _, file := range pkg.Files {
		findings = append(findings, oversizedIn(file, contracts)...)
	}
	return findings
}

func packageInterfaces(pkg *source.Package) (contracts map[string]*ast.InterfaceType) {
	contracts = make(map[string]*ast.InterfaceType)
	for _, file := range pkg.Files {
		maps.Copy(contracts, fileInterfaces(file))
	}
	return contracts
}

func fileInterfaces(file *source.File) (contracts map[string]*ast.InterfaceType) {
	contracts = make(map[string]*ast.InterfaceType)
	for _, spec := range decl.TypeSpecs(file.AST) {
		if contract, ok := spec.Type.(*ast.InterfaceType); ok {
			contracts[spec.Name.Name] = contract
		}
	}
	return contracts
}

func oversizedIn(
	file *source.File,
	contracts map[string]*ast.InterfaceType,
) (findings []finding.Finding) {
	for _, spec := range decl.TypeSpecs(file.AST) {
		findings = append(findings, oversized(file, spec, contracts)...)
	}
	return findings
}

func oversized(
	file *source.File,
	spec *ast.TypeSpec,
	contracts map[string]*ast.InterfaceType,
) []finding.Finding {
	contract, ok := spec.Type.(*ast.InterfaceType)
	if !ok {
		return nil
	}
	count := methodCount(contract, contracts, []string{spec.Name.Name})
	if count <= maxInterfaceMethods {
		return nil
	}
	message := fmt.Sprintf(bigInterfaceMessage, spec.Name.Name, count)
	return []finding.Finding{file.Finding(spec.Pos(), bigInterfaceRule, message)}
}

func methodCount(
	contract *ast.InterfaceType,
	contracts map[string]*ast.InterfaceType,
	visiting []string,
) (count int) {
	for _, field := range contract.Methods.List {
		count += fieldCount(field, contracts, visiting)
	}
	return count
}

func fieldCount(
	field *ast.Field,
	contracts map[string]*ast.InterfaceType,
	visiting []string,
) int {
	if _, ok := field.Type.(*ast.FuncType); ok {
		return 1
	}
	name := decl.TypeName(field.Type)
	embedded, local := contracts[name]
	if !local || slices.Contains(visiting, name) {
		return 0
	}
	return methodCount(embedded, contracts, append(visiting, name))
}
