package codec

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
)

const genBitsPerByte = 8

func genEmitPrimitive(
	w *write.Emitter,
	e *entry.Entry,
	prim gotype.Prim,
) {
	bits := prim.Width * genBitsPerByte
	if e.Lift {
		w.Function(text.SigLiftFlat, e, fmt.Sprintf(text.PrimLiftFlat, fmt.Sprintf(prim.Lift, "in.next()")))
		w.Function(text.SigLoadMem, e, fmt.Sprintf(text.PrimLoadMem, bits, fmt.Sprintf(prim.Lift, "uint64(raw)")))
	}
	if e.Lower {
		w.Function(text.SigLowerFlat, e, fmt.Sprintf(text.PrimLowerFlat, fmt.Sprintf(prim.Lower, "v")))
		w.Function(text.SigStoreMem, e, fmt.Sprintf(text.PrimStoreMem, bits, bits, fmt.Sprintf(prim.Lower, "v")))
	}
}

func genEmitEnum(
	w *write.Emitter,
	e *entry.Entry,
) {
	cases := len(e.Type.Labels)
	bits := layout.DiscWidth(cases) * genBitsPerByte
	if e.Lift {
		w.Function(text.SigLiftFlat, e, fmt.Sprintf(text.EnumLiftFlat, cases, e.Key, e.Go))
		w.Function(text.SigLoadMem, e, fmt.Sprintf(text.EnumLoadMem, bits, cases, e.Key, e.Go))
	}
	genEmitScalarLower(w, e, bits)
}

func genEmitFlags(
	w *write.Emitter,
	e *entry.Entry,
) {
	bits := layout.FlagsWidth(len(e.Type.Labels)) * genBitsPerByte
	if e.Lift {
		w.Function(text.SigLiftFlat, e, fmt.Sprintf(text.FlagsLift, e.Go))
		w.Function(text.SigLoadMem, e, fmt.Sprintf(text.FlagsLoad, bits, e.Go))
	}
	genEmitScalarLower(w, e, bits)
}

func genEmitScalarLower(
	w *write.Emitter,
	e *entry.Entry,
	bits int,
) {
	if !e.Lower {
		return
	}
	w.Function(text.SigLowerFlat, e, text.ScalarLower)
	w.Function(text.SigStoreMem, e, fmt.Sprintf(text.ScalarStore, bits, bits))
}
