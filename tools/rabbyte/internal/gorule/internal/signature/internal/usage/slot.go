package usage

import (
	"go/ast"
	"go/types"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
)

type slot struct {
	value  ast.Expr
	target types.Type
}

func slotsOf(
	file *ast.File,
	info *types.Info,
) (found []slot) {
	ast.Inspect(file, func(node ast.Node) bool {
		found = append(found, slotsAt(info, node)...)
		return true
	})
	for _, function := range decl.Functions(file) {
		found = append(found, returned(info, function)...)
	}
	invoked := invokedConversions(file, info)
	return slices.DeleteFunc(found, func(one slot) bool {
		_, called := invoked[one.value]
		return called || one.target == nil
	})
}

func invokedConversions(
	file *ast.File,
	info *types.Info,
) (values map[ast.Expr]struct{}) {
	values = map[ast.Expr]struct{}{}
	ast.Inspect(file, func(node ast.Node) bool {
		if value, ok := invokedConversion(info, node); ok {
			values[value] = struct{}{}
		}
		return true
	})
	return values
}

func invokedConversion(
	info *types.Info,
	node ast.Node,
) (
	value ast.Expr,
	found bool,
) {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	inner, ok := ast.Unparen(call.Fun).(*ast.CallExpr)
	if !ok || !info.Types[inner.Fun].IsType() {
		return nil, false
	}
	return inner.Args[0], true
}

func slotsAt(
	info *types.Info,
	node ast.Node,
) []slot {
	switch typed := node.(type) {
	case *ast.AssignStmt:
		return assigned(info, typed)
	case *ast.ValueSpec:
		return declared(info, typed)
	case *ast.CompositeLit:
		return composed(info, typed)
	case *ast.CallExpr:
		return passed(info, typed)
	case *ast.SendStmt:
		return sent(info, typed)
	}
	return nil
}

func assigned(
	info *types.Info,
	statement *ast.AssignStmt,
) []slot {
	return paired(info, statement.Rhs, statement.Lhs)
}

func paired(
	info *types.Info,
	values []ast.Expr,
	targets []ast.Expr,
) (found []slot) {
	if len(values) != len(targets) {
		return nil
	}
	for index, value := range values {
		found = append(found, slot{value: value, target: info.TypeOf(targets[index])})
	}
	return found
}

func declared(
	info *types.Info,
	spec *ast.ValueSpec,
) (found []slot) {
	if spec.Type == nil {
		return nil
	}
	for _, value := range spec.Values {
		found = append(found, slot{value: value, target: info.TypeOf(spec.Type)})
	}
	return found
}

func sent(
	info *types.Info,
	statement *ast.SendStmt,
) []slot {
	channel, ok := info.TypeOf(statement.Chan).Underlying().(*types.Chan)
	if !ok {
		return nil
	}
	return []slot{{value: statement.Value, target: channel.Elem()}}
}

func returned(
	info *types.Info,
	function decl.Function,
) (found []slot) {
	results := decl.ParamTypes(function.Type.Results)
	for _, statement := range function.OwnReturns() {
		found = append(found, paired(info, statement.Results, results)...)
	}
	return found
}

func passed(
	info *types.Info,
	call *ast.CallExpr,
) (found []slot) {
	callee := info.Types[call.Fun]
	if callee.IsType() {
		return []slot{{value: call.Args[0], target: callee.Type}}
	}
	if callee.Type == nil {
		return nil
	}
	signature, ok := callee.Type.Underlying().(*types.Signature)
	if !ok {
		return nil
	}
	for index, argument := range call.Args {
		found = append(found, slot{value: argument, target: paramType(signature, call, index)})
	}
	return found
}

func paramType(
	signature *types.Signature,
	call *ast.CallExpr,
	index int,
) types.Type {
	params := signature.Params()
	last := params.Len() - 1
	spread := signature.Variadic() && index >= last && !call.Ellipsis.IsValid()
	if spread {
		return elementOf(params.At(last).Type())
	}
	if index > last {
		return nil
	}
	return params.At(index).Type()
}

func elementOf(container types.Type) types.Type {
	switch typed := container.Underlying().(type) {
	case *types.Slice:
		return typed.Elem()
	case *types.Array:
		return typed.Elem()
	case *types.Map:
		return typed.Elem()
	}
	return nil
}

func composed(
	info *types.Info,
	literal *ast.CompositeLit,
) []slot {
	written := info.TypeOf(literal)
	if written == nil {
		return nil
	}
	if pointer, ok := written.Underlying().(*types.Pointer); ok {
		written = pointer.Elem()
	}
	if fields, ok := written.Underlying().(*types.Struct); ok {
		return fielded(info, literal, fields)
	}
	return elements(literal, written)
}

func fielded(
	info *types.Info,
	literal *ast.CompositeLit,
	fields *types.Struct,
) (found []slot) {
	for index, element := range literal.Elts {
		pair, keyed := element.(*ast.KeyValueExpr)
		if !keyed {
			found = append(found, slot{value: element, target: fields.Field(index).Type()})
			continue
		}
		found = append(found, slot{value: pair.Value, target: info.TypeOf(pair.Key)})
	}
	return found
}

func elements(
	literal *ast.CompositeLit,
	container types.Type,
) (found []slot) {
	for _, element := range literal.Elts {
		found = append(found, elementSlots(element, container)...)
	}
	return found
}

func elementSlots(
	element ast.Expr,
	container types.Type,
) []slot {
	pair, keyed := element.(*ast.KeyValueExpr)
	if !keyed {
		return []slot{{value: element, target: elementOf(container)}}
	}
	value := slot{value: pair.Value, target: elementOf(container)}
	keys, mapped := container.Underlying().(*types.Map)
	if !mapped {
		return []slot{value}
	}
	return []slot{value, {value: pair.Key, target: keys.Key()}}
}
