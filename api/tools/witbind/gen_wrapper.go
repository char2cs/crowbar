package witbind

import (
	"fmt"
	"strings"
)

const (
	genMaxFlatParams  = 16
	genMaxFlatResults = 1
)

const (
	genWrapHead     = "func %s(ctx context.Context, cc *host.CallContext, h *host.ComponentInstance, stack []uint64) error {\n\ta := &abiCtx{ctx: ctx, cc: cc, owner: h}\n\t_ = a\n\tvar err error\n"
	genWrapState    = "\tstate := h.UserState().(*%s)\n"
	genWrapFlatIn   = "\tin := &flatIn{stack: stack}\n"
	genWrapMemIn    = "\tbase := uint32(stack[0])\n"
	genWrapLiftFlat = "\tp%[1]d, err := liftFlat%[2]s(a, in)\n\tif err != nil {\n\t\treturn err\n\t}\n"
	genWrapLiftMem  = "\tp%[1]d, err := loadMem%[2]s(a, base+%[3]d)\n\tif err != nil {\n\t\treturn err\n\t}\n"
	genWrapCallBare = "\terr = %s\n\tif err != nil {\n\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t}\n\treturn nil\n}\n\n"
	genWrapCallRes  = "\tresult, err := %s\n\tif err != nil {\n\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t}\n"
	genWrapOutFlat  = "\tout := &flatOut{stack: stack}\n\treturn lowerFlat%s(a, out, result)\n}\n\n"
	genWrapOutMem   = "\toutPtr, err := a.alloc(%d, %d)\n\tif err != nil {\n\t\treturn err\n\t}\n\tif err = storeMem%s(a, outPtr, result); err != nil {\n\t\treturn err\n\t}\n\tstack[0] = uint64(outPtr)\n\treturn nil\n}\n\n"
	genWrapMethod   = "p0.%s(%s)"
	genWrapImpl     = "state.impl.%s(%s)"
	genWrapArgCtx   = "ctx"
	genWrapName     = "wrap%s%s"
	genWrapSeparate = ", "
)

func genWrapperName(
	iface *WitInterface,
	member genFunc,
) string {
	owner := ""
	if member.Resource != nil {
		owner = genTypeName(member.Resource)
	}
	return fmt.Sprintf(genWrapName, genExported(iface.Name)+owner, member.Go)
}

func genEmitWrapper(
	w *genWriter,
	layout *genLayout,
	iface *WitInterface,
	member genFunc,
) {
	types := genParamTypes(member)
	w.emitf(genWrapHead, genWrapperName(iface, member))
	if !member.hasSelf() {
		w.emitf(genWrapState, genStateType(iface))
	}
	w.raw(genLiftParams(layout, types))
	call := genWrapCall(member, len(types))
	if member.Func.Result == nil {
		w.emitf(genWrapCallBare, call, member.Wire)
		return
	}
	w.emitf(genWrapCallRes, call, member.Wire)
	w.raw(genLowerResult(layout, member.Func.Result))
}

func genWrapCall(
	member genFunc,
	count int,
) string {
	args := []string{genWrapArgCtx}
	first := 0
	if member.hasSelf() {
		first = 1
	}
	for index := first; index < count; index++ {
		args = append(args, fmt.Sprintf("p%d", index))
	}
	joined := strings.Join(args, genWrapSeparate)
	if member.hasSelf() {
		return fmt.Sprintf(genWrapMethod, member.Go, joined)
	}
	return fmt.Sprintf(genWrapImpl, member.Go, joined)
}

func genLiftParams(
	layout *genLayout,
	types []*WitType,
) string {
	if len(types) == 0 {
		return ""
	}
	var builder strings.Builder
	if genFlatTotal(layout, types) <= genMaxFlatParams {
		builder.WriteString(genWrapFlatIn)
		for index, current := range types {
			fmt.Fprintf(&builder, genWrapLiftFlat, index, genKey(current))
		}
		return builder.String()
	}
	offsets, _ := layout.offsets(types)
	builder.WriteString(genWrapMemIn)
	for index, current := range types {
		fmt.Fprintf(&builder, genWrapLiftMem, index, genKey(current), offsets[index])
	}
	return builder.String()
}

func genLowerResult(
	layout *genLayout,
	result *WitType,
) string {
	shape := layout.shape(result)
	if shape.Flat <= genMaxFlatResults {
		return fmt.Sprintf(genWrapOutFlat, genKey(result))
	}
	return fmt.Sprintf(genWrapOutMem, shape.Align, shape.Size, genKey(result))
}
