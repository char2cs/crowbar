package dictated

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	ownModules = "github.com/char2cs/crowbar/"
	loadMode   = packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedModule |
		packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedDeps
)

type observation struct {
	fset    *token.FileSet
	info    *types.Info
	module  string
	healthy map[string]bool
	called  map[string]struct{}
	slots   map[string][]*types.Signature
}

func Params(checked []*source.Package) (excused map[token.Position]struct{}) {
	excused = map[token.Position]struct{}{}
	candidates := candidatesOf(checked)
	if len(candidates) == 0 {
		return excused
	}
	reached := reaches(candidates, checked)
	seen := observe(reached)
	for name, dirs := range reached {
		if _, isCalled := seen.called[name]; isCalled || !seen.isHealthy(dirs) {
			continue
		}
		seen.excuse(excused, name, candidates[name])
	}
	return excused
}

func (seen *observation) excuse(
	excused map[token.Position]struct{},
	name string,
	found candidate,
) {
	for index, param := range decl.ParamTypes(found.decl.Type.Params) {
		if seen.dictates(name, index) {
			excused[Position(found.file.Fset, param.Pos())] = struct{}{}
		}
	}
}

func (seen *observation) isHealthy(dirs map[string]struct{}) bool {
	for dir := range dirs {
		if !seen.healthy[dir] {
			return false
		}
	}
	return true
}

func (seen *observation) dictates(
	name string,
	index int,
) bool {
	return slices.ContainsFunc(seen.slots[name], func(slot *types.Signature) bool {
		return index < slot.Params().Len() && types.Identical(slot.Params().At(index).Type(), types.Typ[types.Bool])
	})
}

func observe(reached map[string]map[string]struct{}) (seen *observation) {
	byModule := map[string][]string{}
	for _, dirs := range reached {
		for dir := range dirs {
			root := moduleRoot(dir)
			byModule[root] = append(byModule[root], dir)
		}
	}
	seen = &observation{fset: token.NewFileSet(), healthy: map[string]bool{}, called: map[string]struct{}{}, slots: map[string][]*types.Signature{}}
	for root, dirs := range byModule {
		slices.Sort(dirs)
		seen.load(root, slices.Compact(dirs))
	}
	return seen
}

func (seen *observation) load(
	root string,
	dirs []string,
) {
	loaded, err := packages.Load(&packages.Config{Mode: loadMode, Dir: root, Fset: seen.fset, Tests: true}, dirs...)
	if err != nil {
		return
	}
	for _, pkg := range loaded {
		seen.read(pkg)
	}
}

func (seen *observation) read(pkg *packages.Package) {
	isClean := len(pkg.Errors) == 0 && len(pkg.IgnoredFiles) == 0
	for _, path := range slices.Concat(pkg.GoFiles, pkg.IgnoredFiles) {
		dir := filepath.Dir(path)
		wasClean, isKnown := seen.healthy[dir]
		seen.healthy[dir] = isClean && (wasClean || !isKnown)
	}
	seen.info, seen.module = pkg.TypesInfo, ""
	if pkg.Module != nil {
		seen.module = pkg.Module.Path
	}
	for _, tree := range pkg.Syntax {
		ast.Inspect(tree, seen.visit)
	}
}

func (seen *observation) visit(node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.CallExpr:
		seen.called[seen.functionKey(seen.unconverted(typed.Fun))] = struct{}{}
	case *ast.CompositeLit:
		seen.literal(typed)
	case *ast.AssignStmt:
		seen.assignment(typed)
	}
	return true
}

func (seen *observation) unconverted(expr ast.Expr) ast.Expr {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	isSingle := ok && len(call.Args) == 1
	if !isSingle || !seen.info.Types[call.Fun].IsType() {
		return expr
	}
	return seen.unconverted(call.Args[0])
}

func (seen *observation) functionKey(expr ast.Expr) string {
	ident := nameOf(expr)
	if ident == nil {
		return ""
	}
	function, ok := seen.info.Uses[ident].(*types.Func)
	if !ok {
		return ""
	}
	return Position(seen.fset, function.Origin().Pos()).String()
}

func (seen *observation) literal(literal *ast.CompositeLit) {
	owner := seen.info.TypeOf(literal)
	if owner == nil {
		return
	}
	structure, ok := deref(owner).Underlying().(*types.Struct)
	if !ok {
		return
	}
	for index, element := range literal.Elts {
		seen.bind(owner, seen.fieldOf(structure, element, index), unkeyed(element))
	}
}

func (seen *observation) fieldOf(
	structure *types.Struct,
	element ast.Expr,
	index int,
) (field *types.Var) {
	pair, isKeyed := element.(*ast.KeyValueExpr)
	if !isKeyed && index >= structure.NumFields() {
		return nil
	}
	if !isKeyed {
		return structure.Field(index)
	}
	key, _ := pair.Key.(*ast.Ident)
	field, _ = seen.info.Uses[key].(*types.Var)
	return field
}

func (seen *observation) assignment(assign *ast.AssignStmt) {
	if len(assign.Lhs) != len(assign.Rhs) {
		return
	}
	for index, target := range assign.Lhs {
		seen.assign(target, assign.Rhs[index])
	}
}

func (seen *observation) assign(
	target ast.Expr,
	value ast.Expr,
) {
	selector, ok := ast.Unparen(target).(*ast.SelectorExpr)
	if !ok {
		return
	}
	selection := seen.info.Selections[selector]
	if selection == nil || len(selection.Index()) != 1 {
		return
	}
	if field, isField := selection.Obj().(*types.Var); isField {
		seen.bind(selection.Recv(), field, value)
	}
}

func (seen *observation) bind(
	owner types.Type,
	field *types.Var,
	value ast.Expr,
) {
	if field == nil || !seen.isOutsideStruct(owner, field) {
		return
	}
	slot, ok := field.Origin().Type().Underlying().(*types.Signature)
	if key := seen.functionKey(value); ok && key != "" {
		seen.slots[key] = append(seen.slots[key], slot)
	}
}

func (seen *observation) isOutsideStruct(
	owner types.Type,
	field *types.Var,
) bool {
	named, ok := deref(owner).(*types.Named)
	if !ok || named.TypeParams().Len() > 0 {
		return false
	}
	return seen.outside(named.Obj().Pkg()) && seen.outside(field.Pkg())
}

func (seen *observation) outside(pkg *types.Package) bool {
	if pkg == nil || strings.HasPrefix(pkg.Path(), ownModules) {
		return false
	}
	return pkg.Path() != seen.module && !strings.HasPrefix(pkg.Path(), seen.module+"/")
}

func deref(typ types.Type) types.Type {
	if pointer, ok := types.Unalias(typ).(*types.Pointer); ok {
		return types.Unalias(pointer.Elem())
	}
	return types.Unalias(typ)
}
