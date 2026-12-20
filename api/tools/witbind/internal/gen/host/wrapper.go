package host

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/callable"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/codec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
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
	iface *model.Interface,
	member callable.Func,
) string {
	owner := ""
	if member.Resource != nil {
		owner = gotype.TypeName(member.Resource)
	}
	return fmt.Sprintf(genWrapName, gotype.Exported(iface.Name)+owner, member.Go)
}

func genEmitWrapper(
	w *write.Emitter,
	geometry *layout.Layout,
	iface *model.Interface,
	member callable.Func,
) {
	types := callable.ParamTypes(member)
	w.Emitf(genWrapHead, genWrapperName(iface, member))
	if !member.HasSelf() {
		w.Emitf(genWrapState, codec.StateType(iface))
	}
	w.Raw(genLiftParams(geometry, types))
	call := genWrapCall(member, len(types))
	if member.Func.Result == nil {
		w.Emitf(genWrapCallBare, call, member.Wire)
		return
	}
	w.Emitf(genWrapCallRes, call, member.Wire)
	w.Raw(genLowerResult(geometry, member.Func.Result))
}

func genWrapCall(
	member callable.Func,
	count int,
) string {
	args := []string{genWrapArgCtx}
	first := 0
	if member.HasSelf() {
		first = 1
	}
	for index := first; index < count; index++ {
		args = append(args, fmt.Sprintf("p%d", index))
	}
	joined := strings.Join(args, genWrapSeparate)
	if member.HasSelf() {
		return fmt.Sprintf(genWrapMethod, member.Go, joined)
	}
	return fmt.Sprintf(genWrapImpl, member.Go, joined)
}

func genLiftParams(
	geometry *layout.Layout,
	types []*model.Type,
) string {
	if len(types) == 0 {
		return ""
	}
	var builder strings.Builder
	if callable.FlatTotal(geometry, types) <= genMaxFlatParams {
		builder.WriteString(genWrapFlatIn)
		for index, current := range types {
			fmt.Fprintf(&builder, genWrapLiftFlat, index, gotype.Key(current))
		}
		return builder.String()
	}
	offsets, _ := geometry.Offsets(types)
	builder.WriteString(genWrapMemIn)
	for index, current := range types {
		fmt.Fprintf(&builder, genWrapLiftMem, index, gotype.Key(current), offsets[index])
	}
	return builder.String()
}

func genLowerResult(
	geometry *layout.Layout,
	result *model.Type,
) string {
	shape := geometry.Shape(result)
	if shape.Flat <= genMaxFlatResults {
		return fmt.Sprintf(genWrapOutFlat, gotype.Key(result))
	}
	return fmt.Sprintf(genWrapOutMem, shape.Align, shape.Size, gotype.Key(result))
}
