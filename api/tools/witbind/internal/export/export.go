package export

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/binding"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/decl"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/function"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wrapper"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

const (
	genExportDecl = `type Exports interface {
%[1]s}

type exports struct {
	caller *host.ComponentInstance
%[2]s}

func Bind(caller *host.ComponentInstance, callee *wacogo.ComponentInstance) (Exports, error) {
	instance := callee.ExportedInstance(ID)
	if instance == nil {
		return nil, fmt.Errorf("component does not export %%s", ID)
	}
	bound := &exports{caller: caller}
%[3]s	return bound, nil
}

`
	genExportField = "\t%s *host.ExportedFunc\n"
	genExportBind  = "\tif instance.ExportedFunc(%[2]q) == nil {\n\t\treturn nil, fmt.Errorf(\"%%s: missing export %[2]s\", ID)\n\t}\n\tbound.%[1]s = host.WrapExportedFunc(instance.ExportedFunc(%[2]q))\n"
	genExportCall  = `func (g *exports) %[1]s {
%[2]s	err := g.%[3]s.CallRaw(ctx, g.caller,
		func(caller, callee *host.CallContext, stack []uint64) error {
			a := abi.NewCtx(ctx, callee, g.caller)
			_ = a
%[4]s		},
		func(caller, callee *host.CallContext, stack []uint64) error {
			a := abi.NewCtx(ctx, callee, g.caller)
			_ = a
%[5]s		},
	)
	return %[6]s
}

`
	genExportVar       = "\tvar result %s\n"
	genExportFlatParam = "\t\t\tout := abi.NewOut(stack)\n"
	genExportLower     = "\t\t\tif err := %s(a, out, p%d); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n"
	genExportMemHead   = "\t\t\tbase, err := a.Alloc(%d, %d)\n\t\t\tif err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t\tstack[0] = uint64(base)\n"
	genExportStore     = "\t\t\tif err := %s(a, base+%d, p%d); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n"
	genExportReturn    = "\t\t\treturn nil\n"
	genExportLiftFlat  = "\t\t\tin := abi.NewIn(stack)\n\t\t\tvalue, err := %s(a, in)\n\t\t\tif err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t\tresult = value\n\t\t\treturn nil\n"
	genExportLiftMem   = "\t\t\tvalue, err := %s(a, uint32(stack[0]))\n\t\t\tif err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t\tresult = value\n\t\t\treturn nil\n"
)

func EmitExported(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	iface *model.Interface,
) {
	w.Emitf(binding.IDConst, iface.ID)
	decl.EmitTypes(w, q, iface)
	var methods, fields, binds strings.Builder
	for _, member := range function.FuncsOf(iface) {
		fmt.Fprintf(&methods, decl.Method, decl.SignatureOf(q, member))
		field := typing.Local(member.Func.Name)
		fmt.Fprintf(&fields, genExportField, field)
		fmt.Fprintf(&binds, genExportBind, field, member.Wire)
	}
	w.Emitf(genExportDecl, methods.String(), fields.String(), binds.String())
	for _, member := range function.FuncsOf(iface) {
		w.Emitf(genExportCall, genExportSignature(q, member), genResultVar(q, member), typing.Local(member.Func.Name), genExportParams(layout, member), genExportLift(layout, member), genExportReturnOf(member))
	}
}

func genResultVar(
	q typing.Qual,
	member function.Func,
) string {
	if member.Func.Result == nil {
		return ""
	}
	return fmt.Sprintf(genExportVar, typing.GoType(q, member.Func.Result))
}

func genExportReturnOf(member function.Func) string {
	if member.Func.Result == nil {
		return "err"
	}
	return "result, err"
}

func genExportSignature(
	q typing.Qual,
	member function.Func,
) string {
	params := []string{"ctx context.Context"}
	for index, param := range member.Func.Params {
		params = append(params, fmt.Sprintf("p%d %s", index, typing.GoType(q, param.Type)))
	}
	results := "error"
	if member.Func.Result != nil {
		results = fmt.Sprintf("(%s, error)", typing.GoType(q, member.Func.Result))
	}
	return fmt.Sprintf("%s(%s) %s", member.Go, strings.Join(params, ", "), results)
}

func genExportParams(
	layout *layoutpkg.Layout,
	member function.Func,
) string {
	types := function.ParamTypes(member)
	if len(types) == 0 {
		return genExportReturn
	}
	var builder strings.Builder
	if function.FlatTotal(layout, types) <= wrapper.MaxFlatParams {
		builder.WriteString(genExportFlatParam)
		for index, current := range types {
			fmt.Fprintf(&builder, genExportLower, typing.Call(typing.OpLowerFlat, typing.Key(current)), index)
		}
		builder.WriteString(genExportReturn)
		return builder.String()
	}
	offsets, shape := layout.Offsets(types)
	fmt.Fprintf(&builder, genExportMemHead, shape.Align, shape.Size)
	for index, current := range types {
		fmt.Fprintf(&builder, genExportStore, typing.Call(typing.OpStoreMem, typing.Key(current)), offsets[index], index)
	}
	builder.WriteString(genExportReturn)
	return builder.String()
}

func genExportLift(
	layout *layoutpkg.Layout,
	member function.Func,
) string {
	if member.Func.Result == nil {
		return genExportReturn
	}
	if layout.Shape(member.Func.Result).Flat <= wrapper.MaxFlatResults {
		return fmt.Sprintf(genExportLiftFlat, typing.Call(typing.OpLiftFlat, typing.Key(member.Func.Result)))
	}
	return fmt.Sprintf(genExportLiftMem, typing.Call(typing.OpLoadMem, typing.Key(member.Func.Result)))
}
