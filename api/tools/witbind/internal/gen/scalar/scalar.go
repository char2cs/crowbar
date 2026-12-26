package scalar

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
)

const BitsPerByte = 8

func EmitPrimitive(
	w *writer.Writer,
	e *collect.Entry,
	prim typing.Prim,
) {
	bits := prim.Width * BitsPerByte
	if e.Lift {
		w.Function(writer.SigLiftFlat, e, fmt.Sprintf(genPrimLiftFlat, fmt.Sprintf(prim.Lift, "in.Next()")))
		w.Function(writer.SigLoadMem, e, fmt.Sprintf(genPrimLoadMem, bits, fmt.Sprintf(prim.Lift, "uint64(raw)")))
	}
	if e.Lower {
		w.Function(writer.SigLowerFlat, e, fmt.Sprintf(genPrimLowerFlat, fmt.Sprintf(prim.Lower, "v")))
		w.Function(writer.SigStoreMem, e, fmt.Sprintf(genPrimStoreMem, bits, bits, fmt.Sprintf(prim.Lower, "v")))
	}
}

func EmitEnum(
	w *writer.Writer,
	e *collect.Entry,
) {
	cases := len(e.Type.Labels)
	bits := layout.DiscWidth(cases) * BitsPerByte
	if e.Lift {
		w.Function(writer.SigLiftFlat, e, fmt.Sprintf(genEnumLiftFlat, cases, e.Key, e.Go))
		w.Function(writer.SigLoadMem, e, fmt.Sprintf(genEnumLoadMem, bits, cases, e.Key, e.Go))
	}
	genEmitScalarLower(w, e, bits)
}

func EmitFlags(
	w *writer.Writer,
	e *collect.Entry,
) {
	bits := layout.FlagsWidth(len(e.Type.Labels)) * BitsPerByte
	if e.Lift {
		w.Function(writer.SigLiftFlat, e, fmt.Sprintf(genFlagsLift, e.Go))
		w.Function(writer.SigLoadMem, e, fmt.Sprintf(genFlagsLoad, bits, e.Go))
	}
	genEmitScalarLower(w, e, bits)
}

func genEmitScalarLower(
	w *writer.Writer,
	e *collect.Entry,
	bits int,
) {
	if !e.Lower {
		return
	}
	w.Function(writer.SigLowerFlat, e, genScalarLower)
	w.Function(writer.SigStoreMem, e, fmt.Sprintf(genScalarStore, bits, bits))
}
