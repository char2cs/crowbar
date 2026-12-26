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
	exportedImplRule    = 13
	exportedImplMessage = "%s implements %s; unexport the struct and expose the interface"
)

func exportedImplCheck(pkg *source.Package) (findings []finding.Finding) {
	contracts := exportedContracts(pkg)
	methods := methodSets(pkg)
	for _, file := range pkg.Files {
		findings = append(findings, implementations(file, contracts, methods)...)
	}
	return findings
}

func exportedContracts(pkg *source.Package) (contracts map[string][]string) {
	contracts = map[string][]string{}
	for _, file := range pkg.Files {
		maps.Copy(contracts, fileContracts(file))
	}
	return contracts
}

func fileContracts(file *source.File) (contracts map[string][]string) {
	contracts = map[string][]string{}
	if file.IsTest() {
		return contracts
	}
	for _, spec := range decl.TypeSpecs(file.AST) {
		contract, isInterface := spec.Type.(*ast.InterfaceType)
		if isInterface && spec.Name.IsExported() {
			contracts[spec.Name.Name] = explicitMethods(contract)
		}
	}
	return contracts
}

func explicitMethods(contract *ast.InterfaceType) (names []string) {
	for _, field := range contract.Methods.List {
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
	}
	return names
}

func methodSets(pkg *source.Package) (sets map[string][]string) {
	sets = map[string][]string{}
	for _, file := range pkg.Files {
		addMethods(sets, file)
	}
	return sets
}

func addMethods(
	sets map[string][]string,
	file *source.File,
) {
	for _, function := range decl.FuncDecls(file.AST) {
		if function.Recv != nil && len(function.Recv.List) > 0 {
			owner := receiverTypeName(function.Recv.List[0].Type)
			sets[owner] = append(sets[owner], function.Name.Name)
		}
	}
}

func implementations(
	file *source.File,
	contracts map[string][]string,
	methods map[string][]string,
) (findings []finding.Finding) {
	if file.IsTest() {
		return nil
	}
	for _, spec := range decl.TypeSpecs(file.AST) {
		_, isStruct := spec.Type.(*ast.StructType)
		exportedStruct := isStruct && spec.Name.IsExported()
		contract, found := implemented(methods[spec.Name.Name], contracts)
		if exportedStruct && found {
			message := fmt.Sprintf(exportedImplMessage, spec.Name.Name, contract)
			findings = append(findings, file.Finding(spec.Pos(), exportedImplRule, message))
		}
	}
	return findings
}

func implemented(
	owned []string,
	contracts map[string][]string,
) (
	contract string,
	found bool,
) {
	for _, name := range slices.Sorted(maps.Keys(contracts)) {
		required := contracts[name]
		if len(required) > 0 && isSubset(required, owned) {
			return name, true
		}
	}
	return "", false
}

func isSubset(
	required []string,
	owned []string,
) bool {
	return slices.IndexFunc(required, func(name string) bool {
		return !slices.Contains(owned, name)
	}) < 0
}
