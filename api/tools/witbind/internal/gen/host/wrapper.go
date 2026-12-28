package host

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/function"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/handle"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	MaxFlatParams  = 16
	MaxFlatResults = 1
)

const (
	genWrapHead     = "func %s(ctx context.Context, cc *host.CallContext, h *host.ComponentInstance, stack []uint64) error {\n\tdefer abi.EnterHost(ctx)()\n\ta := abi.NewCtx(ctx, cc, h)\n\t_ = a\n\tvar err error\n"
	genWrapState    = "\tstate := h.UserState().(*%s)\n"
	genWrapFlatIn   = "\tin := abi.NewIn(stack)\n"
	genWrapMemIn    = "\tbase := uint32(stack[0])\n"
	genWrapLiftFlat = "\tp%[1]d, err := %[2]s(a, in)\n\tif err != nil {\n\t\treturn err\n\t}\n"
	genWrapLiftMem  = "\tp%[1]d, err := %[2]s(a, base+%[3]d)\n\tif err != nil {\n\t\treturn err\n\t}\n"
	genWrapCallBare = "\terr = %s\n\tif err != nil {\n\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t}\n\treturn nil\n}\n\n"
	genWrapCallRes  = "\tresult, err := %s\n\tif err != nil {\n\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t}\n"
	genWrapOutFlat  = "\tout := abi.NewOut(stack)\n\treturn %s(a, out, result)\n}\n\n"
	genWrapOutMem   = "\toutPtr, err := a.Alloc(%d, %d)\n\tif err != nil {\n\t\treturn err\n\t}\n\tif err = %s(a, outPtr, result); err != nil {\n\t\treturn err\n\t}\n\tstack[0] = uint64(outPtr)\n\treturn nil\n}\n\n"
	genWrapMethod   = "p0.%s(%s)"
	genWrapImpl     = "state.impl.%s(%s)"
	genWrapArgCtx   = "ctx"
	genWrapName     = "wrap%s%s"
	genWrapSeparate = ", "
)

func WrapperName(
	iface *model.Interface,
	member function.Func,
) string {
	owner := ""
	if member.Resource != nil {
		owner = typing.KeyName(member.Resource)
	}
	return fmt.Sprintf(genWrapName, typing.Exported(iface.Name)+owner, member.Go)
}

func EmitWrapper(
	w *writer.Writer,
	layout *layoutpkg.Layout,
	iface *model.Interface,
	member function.Func,
) {
	types := function.ParamTypes(member)
	w.Emitf(genWrapHead, WrapperName(iface, member))
	if !member.HasSelf() {
		w.Emitf(genWrapState, handle.StateType(iface))
	}
	w.Raw(genLiftParams(layout, types))
	call := genWrapCall(member, len(types))
	if member.Func.Result == nil {
		w.Emitf(genWrapCallBare, call, member.Wire)
		return
	}
	w.Emitf(genWrapCallRes, call, member.Wire)
	w.Raw(genLowerResult(layout, member.Func.Result))
}

func genWrapCall(
	member function.Func,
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
	layout *layoutpkg.Layout,
	types []*model.Type,
) string {
	if len(types) == 0 {
		return ""
	}
	var builder strings.Builder
	if function.FlatTotal(layout, types) <= MaxFlatParams {
		builder.WriteString(genWrapFlatIn)
		for index, current := range types {
			fmt.Fprintf(&builder, genWrapLiftFlat, index, typing.Call(typing.OpLiftFlat, typing.Key(current)))
		}
		return builder.String()
	}
	offsets, _ := layout.Offsets(types)
	builder.WriteString(genWrapMemIn)
	for index, current := range types {
		fmt.Fprintf(&builder, genWrapLiftMem, index, typing.Call(typing.OpLoadMem, typing.Key(current)), offsets[index])
	}
	return builder.String()
}

func genLowerResult(
	layout *layoutpkg.Layout,
	result *model.Type,
) string {
	shape := layout.Shape(result)
	if shape.Flat <= MaxFlatResults {
		return fmt.Sprintf(genWrapOutFlat, typing.Call(typing.OpLowerFlat, typing.Key(result)))
	}
	return fmt.Sprintf(genWrapOutMem, shape.Align, shape.Size, typing.Call(typing.OpStoreMem, typing.Key(result)))
}
