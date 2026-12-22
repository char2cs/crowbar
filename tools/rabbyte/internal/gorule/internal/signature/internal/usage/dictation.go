package usage

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/packages"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
)

type dictation struct {
	owner   module
	granted map[Position]map[int]struct{}
	denied  map[Position]struct{}
}

func newDictation(owner module) *dictation {
	return &dictation{owner: owner, granted: map[Position]map[int]struct{}{}, denied: map[Position]struct{}{}}
}

func (record *dictation) observe(pkg *packages.Package) {
	accounted := map[*ast.Ident]struct{}{}
	for _, file := range pkg.Syntax {
		record.observeFile(pkg, file, accounted)
	}
	for ident, object := range pkg.TypesInfo.Uses {
		function, ok := object.(*types.Func)
		_, outside := accounted[ident]
		if ok && !outside {
			record.denied[positionOf(pkg.Fset, function.Origin().Pos())] = struct{}{}
		}
	}
}

func (record *dictation) observeFile(
	pkg *packages.Package,
	file *ast.File,
	accounted map[*ast.Ident]struct{},
) {
	for _, one := range slotsOf(file, pkg.TypesInfo) {
		record.implemented(pkg, one)
		ident := record.valueUsed(pkg, one)
		if ident != nil {
			accounted[ident] = struct{}{}
		}
	}
}

func (record *dictation) valueUsed(
	pkg *packages.Package,
	one slot,
) *ast.Ident {
	ident, function := referenced(pkg.TypesInfo, one.value)
	if function == nil || record.ours(one.target) {
		return nil
	}
	signature, ok := one.target.Underlying().(*types.Signature)
	if !ok {
		return nil
	}
	indexes := record.dictatedBools(signature)
	if len(indexes) == 0 {
		return nil
	}
	record.grant(pkg.Fset, function, indexes)
	return ident
}

func (record *dictation) ours(target types.Type) bool {
	named, ok := types.Unalias(target).(*types.Named)
	return ok && !record.owner.foreign(named.Obj().Pkg())
}

func referenced(
	info *types.Info,
	value ast.Expr,
) (
	ident *ast.Ident,
	function *types.Func,
) {
	switch typed := ast.Unparen(value).(type) {
	case *ast.Ident:
		ident = typed
	case *ast.SelectorExpr:
		ident = selected(info, typed)
	}
	if ident == nil {
		return nil, nil
	}
	function, _ = info.Uses[ident].(*types.Func)
	return ident, function
}

func selected(
	info *types.Info,
	selector *ast.SelectorExpr,
) *ast.Ident {
	selection, ok := info.Selections[selector]
	if ok && selection.Kind() == types.MethodExpr {
		return nil
	}
	return selector.Sel
}

func (record *dictation) implemented(
	pkg *packages.Package,
	one slot,
) {
	contract, ok := one.target.Underlying().(*types.Interface)
	concrete := pkg.TypesInfo.TypeOf(one.value)
	converted := ok && concrete != nil
	if !converted || types.IsInterface(concrete) {
		return
	}
	for method := range contract.Methods() {
		record.implementedMethod(pkg.Fset, concrete, method)
	}
}

func (record *dictation) implementedMethod(
	fset *token.FileSet,
	concrete types.Type,
	method *types.Func,
) {
	indexes := record.dictatedBools(method.Signature())
	if len(indexes) == 0 {
		return
	}
	object, _, _ := types.LookupFieldOrMethod(concrete, false, method.Pkg(), method.Name())
	if function, ok := object.(*types.Func); ok {
		record.grant(fset, function, indexes)
	}
}

func (record *dictation) dictatedBools(signature *types.Signature) (indexes []int) {
	params := signature.Params()
	for index := range params.Len() {
		declared := params.At(index).Origin()
		dictated := record.owner.foreign(declared.Pkg()) && carriesBool(declared.Type())
		if dictated {
			indexes = append(indexes, index)
		}
	}
	return indexes
}

func carriesBool(written types.Type) bool {
	switch typed := types.Unalias(written).(type) {
	case *types.Basic:
		return typed.Kind() == types.Bool
	case *types.Map:
		return carriesBool(typed.Key()) || carriesBool(typed.Elem())
	case *types.Signature:
		return slices.ContainsFunc(slices.Collect(typed.Params().Variables()), func(param *types.Var) bool {
			return carriesBool(param.Type())
		})
	case interface{ Elem() types.Type }:
		return carriesBool(typed.Elem())
	}
	return false
}

func (record *dictation) grant(
	fset *token.FileSet,
	function *types.Func,
	indexes []int,
) {
	key := positionOf(fset, function.Origin().Pos())
	if record.granted[key] == nil {
		record.granted[key] = map[int]struct{}{}
	}
	for _, index := range indexes {
		record.granted[key][index] = struct{}{}
	}
}

func positionOf(
	fset *token.FileSet,
	pos token.Pos,
) Position {
	resolved := fset.Position(pos)
	return Position{Path: resolved.Filename, Offset: resolved.Offset}
}

func (record *dictation) params(
	loaded []*packages.Package,
	unchecked references,
) (params map[Position]struct{}) {
	params = map[Position]struct{}{}
	for _, pkg := range loaded {
		record.collect(pkg, unchecked, params)
	}
	return params
}

func (record *dictation) collect(
	pkg *packages.Package,
	unchecked references,
	params map[Position]struct{},
) {
	for _, file := range pkg.Syntax {
		for _, function := range decl.FuncDecls(file) {
			record.collectDecl(pkg.Fset, function, unchecked, params)
		}
	}
}

func (record *dictation) collectDecl(
	fset *token.FileSet,
	function *ast.FuncDecl,
	unchecked references,
	params map[Position]struct{},
) {
	key := positionOf(fset, function.Name.Pos())
	_, denied := record.denied[key]
	if denied || unchecked.reach(key.Path, function.Name) {
		return
	}
	first := 0
	for _, field := range function.Type.Params.List {
		count := max(1, len(field.Names))
		if covered(record.granted[key], first, count) {
			params[positionOf(fset, field.Type.Pos())] = struct{}{}
		}
		first += count
	}
}

func covered(
	granted map[int]struct{},
	first int,
	count int,
) bool {
	for index := first; index < first+count; index++ {
		if _, ok := granted[index]; !ok {
			return false
		}
	}
	return true
}
