package host

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/callable"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/declare"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genExportDecl = `type %[1]s interface {
%[2]s}

type %[3]s struct {
	caller *host.ComponentInstance
%[4]s}

func Bind%[1]s(caller *host.ComponentInstance, callee *wacogo.ComponentInstance) (%[1]s, error) {
	instance := callee.ExportedInstance(%[1]sID)
	if instance == nil {
		return nil, fmt.Errorf("component does not export %%s", %[1]sID)
	}
	bound := &%[3]s{caller: caller}
%[5]s	return bound, nil
}

`
	genExportField = "\t%s *host.ExportedFunc\n"
	genExportBind  = "\tif instance.ExportedFunc(%[2]q) == nil {\n\t\treturn nil, fmt.Errorf(\"%%s: missing export %[2]s\", %[3]sID)\n\t}\n\tbound.%[1]s = host.WrapExportedFunc(instance.ExportedFunc(%[2]q))\n"
	genExportCall  = `func (g *%[1]s) %[2]s {
%[3]s	err := g.%[4]s.CallRaw(ctx, g.caller,
		func(caller, callee *host.CallContext, stack []uint64) error {
			a := &abiCtx{ctx: ctx, cc: callee, owner: g.caller}
			_ = a
%[5]s		},
		func(caller, callee *host.CallContext, stack []uint64) error {
			a := &abiCtx{ctx: ctx, cc: callee, owner: g.caller}
			_ = a
%[6]s		},
	)
	return %[7]s
}

`
	genExportVar       = "\tvar result %s\n"
	genExportFlatParam = "\t\t\tout := &flatOut{stack: stack}\n"
	genExportLower     = "\t\t\tif err := lowerFlat%s(a, out, p%d); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n"
	genExportMemHead   = "\t\t\tbase, err := a.alloc(%d, %d)\n\t\t\tif err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t\tstack[0] = uint64(base)\n"
	genExportStore     = "\t\t\tif err := storeMem%s(a, base+%d, p%d); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n"
	genExportReturn    = "\t\t\treturn nil\n"
	genExportLiftFlat  = "\t\t\tin := &flatIn{stack: stack}\n\t\t\tvalue, err := liftFlat%s(a, in)\n\t\t\tif err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t\tresult = value\n\t\t\treturn nil\n"
	genExportLiftMem   = "\t\t\tvalue, err := loadMem%s(a, uint32(stack[0]))\n\t\t\tif err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t\tresult = value\n\t\t\treturn nil\n"
)

func EmitExported(
	w *write.Emitter,
	geometry *layout.Layout,
	iface *model.Interface,
) {
	name := gotype.Exported(iface.Name)
	w.Emitf(text.IDConst, name, iface.ID)
	declare.EmitTypes(w, iface)
	var methods, fields, binds strings.Builder
	for _, member := range callable.FuncsOf(iface) {
		fmt.Fprintf(&methods, declare.DeclMethod, declare.SignatureOf(member))
		field := gotype.Local(member.Func.Name)
		fmt.Fprintf(&fields, genExportField, field)
		fmt.Fprintf(&binds, genExportBind, field, member.Wire, name)
	}
	impl := genExportImplName(iface)
	w.Emitf(genExportDecl, name, methods.String(), impl, fields.String(), binds.String())
	for _, member := range callable.FuncsOf(iface) {
		w.Emitf(genExportCall, impl, genExportSignature(member), genResultVar(member), gotype.Local(member.Func.Name), genExportParams(geometry, member), genExportLift(geometry, member), genExportReturnOf(member))
	}
}

func genExportImplName(iface *model.Interface) string {
	return gotype.Local(iface.Name) + "Exports"
}

func genResultVar(member callable.Func) string {
	if member.Func.Result == nil {
		return ""
	}
	return fmt.Sprintf(genExportVar, gotype.GoType(member.Func.Result))
}

func genExportReturnOf(member callable.Func) string {
	if member.Func.Result == nil {
		return "err"
	}
	return "result, err"
}

func genExportSignature(member callable.Func) string {
	params := []string{"ctx context.Context"}
	for index, param := range member.Func.Params {
		params = append(params, fmt.Sprintf("p%d %s", index, gotype.GoType(param.Type)))
	}
	results := "error"
	if member.Func.Result != nil {
		results = fmt.Sprintf("(%s, error)", gotype.GoType(member.Func.Result))
	}
	return fmt.Sprintf("%s(%s) %s", member.Go, strings.Join(params, ", "), results)
}

func genExportParams(
	geometry *layout.Layout,
	member callable.Func,
) string {
	types := callable.ParamTypes(member)
	if len(types) == 0 {
		return genExportReturn
	}
	var builder strings.Builder
	if callable.FlatTotal(geometry, types) <= genMaxFlatParams {
		builder.WriteString(genExportFlatParam)
		for index, current := range types {
			fmt.Fprintf(&builder, genExportLower, gotype.Key(current), index)
		}
		builder.WriteString(genExportReturn)
		return builder.String()
	}
	offsets, shape := geometry.Offsets(types)
	fmt.Fprintf(&builder, genExportMemHead, shape.Align, shape.Size)
	for index, current := range types {
		fmt.Fprintf(&builder, genExportStore, gotype.Key(current), offsets[index], index)
	}
	builder.WriteString(genExportReturn)
	return builder.String()
}

func genExportLift(
	geometry *layout.Layout,
	member callable.Func,
) string {
	if member.Func.Result == nil {
		return genExportReturn
	}
	if geometry.Shape(member.Func.Result).Flat <= genMaxFlatResults {
		return fmt.Sprintf(genExportLiftFlat, gotype.Key(member.Func.Result))
	}
	return fmt.Sprintf(genExportLiftMem, gotype.Key(member.Func.Result))
}
