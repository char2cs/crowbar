package contract

import (
	"go/ast"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

type scope struct {
	pkg       *source.Package
	contracts map[string]*ast.InterfaceType
	files     map[string]*source.File
}

func (here scope) add(
	file *source.File,
	spec *ast.TypeSpec,
) {
	if contract, ok := spec.Type.(*ast.InterfaceType); ok {
		here.contracts[spec.Name.Name] = contract
		here.files[spec.Name.Name] = file
	}
}

func (here scope) methodCount(
	contract *ast.InterfaceType,
	file *source.File,
	visiting []string,
) (count int) {
	for _, field := range contract.Methods.List {
		count += here.fieldCount(field, file, visiting)
	}
	return count
}

func (here scope) fieldCount(
	field *ast.Field,
	file *source.File,
	visiting []string,
) int {
	switch typed := field.Type.(type) {
	case *ast.FuncType:
		return 1
	case *ast.SelectorExpr:
		return here.importedCount(typed, file, visiting)
	}
	name := decl.TypeName(field.Type)
	embedded, local := here.contracts[name]
	if !local || slices.Contains(visiting, name) {
		return 0
	}
	return here.methodCount(embedded, here.files[name], append(visiting, name))
}

func (here scope) importedCount(
	selector *ast.SelectorExpr,
	file *source.File,
	visiting []string,
) int {
	importPath := importedPath(selector, file)
	owner := here.pkg.Module[importPath]
	if owner == nil {
		return 0
	}
	key := importPath + "." + selector.Sel.Name
	peer := declare(owner)
	embedded, found := peer.contracts[selector.Sel.Name]
	if !found || slices.Contains(visiting, key) {
		return 0
	}
	return peer.methodCount(embedded, peer.files[selector.Sel.Name], append(visiting, key))
}

func importedPath(
	selector *ast.SelectorExpr,
	file *source.File,
) string {
	ident, ok := selector.X.(*ast.Ident)
	if !ok {
		return ""
	}
	for _, spec := range file.AST.Imports {
		if decl.ImportName(spec) == ident.Name {
			return decl.ImportPath(spec)
		}
	}
	return ""
}
