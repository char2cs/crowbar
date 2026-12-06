package witbind

import (
	"fmt"
	"strings"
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

func genEmitExported(
	w *genWriter,
	layout *genLayout,
	iface *WitInterface,
) {
	name := genExported(iface.Name)
	w.emitf(genIDConst, name, iface.ID)
	genEmitTypes(w, iface)
	var methods, fields, binds strings.Builder
	for _, member := range genFuncsOf(iface) {
		fmt.Fprintf(&methods, genDeclMethod, genSignatureOf(member))
		field := genLocal(member.Func.Name)
		fmt.Fprintf(&fields, genExportField, field)
		fmt.Fprintf(&binds, genExportBind, field, member.Wire, name)
	}
	impl := genExportImplName(iface)
	w.emitf(genExportDecl, name, methods.String(), impl, fields.String(), binds.String())
	for _, member := range genFuncsOf(iface) {
		w.emitf(genExportCall, impl, genExportSignature(member), genResultVar(member), genLocal(member.Func.Name), genExportParams(layout, member), genExportLift(layout, member), genExportReturnOf(member))
	}
}

func genExportImplName(iface *WitInterface) string {
	return genLocal(iface.Name) + "Exports"
}

func genResultVar(member genFunc) string {
	if member.Func.Result == nil {
		return ""
	}
	return fmt.Sprintf(genExportVar, genGoType(member.Func.Result))
}

func genExportReturnOf(member genFunc) string {
	if member.Func.Result == nil {
		return "err"
	}
	return "result, err"
}

func genExportSignature(member genFunc) string {
	params := []string{"ctx context.Context"}
	for index, param := range member.Func.Params {
		params = append(params, fmt.Sprintf("p%d %s", index, genGoType(param.Type)))
	}
	results := "error"
	if member.Func.Result != nil {
		results = fmt.Sprintf("(%s, error)", genGoType(member.Func.Result))
	}
	return fmt.Sprintf("%s(%s) %s", member.Go, strings.Join(params, ", "), results)
}

func genExportParams(
	layout *genLayout,
	member genFunc,
) string {
	types := genParamTypes(member)
	if len(types) == 0 {
		return genExportReturn
	}
	var builder strings.Builder
	if genFlatTotal(layout, types) <= genMaxFlatParams {
		builder.WriteString(genExportFlatParam)
		for index, current := range types {
			fmt.Fprintf(&builder, genExportLower, genKey(current), index)
		}
		builder.WriteString(genExportReturn)
		return builder.String()
	}
	offsets, shape := layout.offsets(types)
	fmt.Fprintf(&builder, genExportMemHead, shape.Align, shape.Size)
	for index, current := range types {
		fmt.Fprintf(&builder, genExportStore, genKey(current), offsets[index], index)
	}
	builder.WriteString(genExportReturn)
	return builder.String()
}

func genExportLift(
	layout *genLayout,
	member genFunc,
) string {
	if member.Func.Result == nil {
		return genExportReturn
	}
	if layout.shape(member.Func.Result).Flat <= genMaxFlatResults {
		return fmt.Sprintf(genExportLiftFlat, genKey(member.Func.Result))
	}
	return fmt.Sprintf(genExportLiftMem, genKey(member.Func.Result))
}
