package contract

import (
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func Count(
	pkg *source.Package,
	file *source.File,
	spec *ast.TypeSpec,
) int {
	contract, ok := spec.Type.(*ast.InterfaceType)
	if !ok {
		return 0
	}
	return declare(pkg).methodCount(contract, file, []string{spec.Name.Name})
}

func declare(pkg *source.Package) (here scope) {
	here = scope{
		pkg:       pkg,
		contracts: make(map[string]*ast.InterfaceType),
		files:     make(map[string]*source.File),
	}
	for _, file := range pkg.Files {
		for _, spec := range decl.TypeSpecs(file.AST) {
			here.add(file, spec)
		}
	}
	return here
}
