package witbind

import "fmt"

const genBitsPerByte = 8

func genEmitPrimitive(
	w *genWriter,
	e *genEntry,
	prim genPrim,
) {
	bits := prim.Width * genBitsPerByte
	if e.Lift {
		w.function(genSigLiftFlat, e, fmt.Sprintf(genPrimLiftFlat, fmt.Sprintf(prim.Lift, "in.next()")))
		w.function(genSigLoadMem, e, fmt.Sprintf(genPrimLoadMem, bits, fmt.Sprintf(prim.Lift, "uint64(raw)")))
	}
	if e.Lower {
		w.function(genSigLowerFlat, e, fmt.Sprintf(genPrimLowerFlat, fmt.Sprintf(prim.Lower, "v")))
		w.function(genSigStoreMem, e, fmt.Sprintf(genPrimStoreMem, bits, bits, fmt.Sprintf(prim.Lower, "v")))
	}
}

func genEmitEnum(
	w *genWriter,
	e *genEntry,
) {
	cases := len(e.Type.Labels)
	bits := genDiscWidth(cases) * genBitsPerByte
	if e.Lift {
		w.function(genSigLiftFlat, e, fmt.Sprintf(genEnumLiftFlat, cases, e.Key, e.Go))
		w.function(genSigLoadMem, e, fmt.Sprintf(genEnumLoadMem, bits, cases, e.Key, e.Go))
	}
	genEmitScalarLower(w, e, bits)
}

func genEmitFlags(
	w *genWriter,
	e *genEntry,
) {
	bits := genFlagsWidth(len(e.Type.Labels)) * genBitsPerByte
	if e.Lift {
		w.function(genSigLiftFlat, e, fmt.Sprintf(genFlagsLift, e.Go))
		w.function(genSigLoadMem, e, fmt.Sprintf(genFlagsLoad, bits, e.Go))
	}
	genEmitScalarLower(w, e, bits)
}

func genEmitScalarLower(
	w *genWriter,
	e *genEntry,
	bits int,
) {
	if !e.Lower {
		return
	}
	w.function(genSigLowerFlat, e, genScalarLower)
	w.function(genSigStoreMem, e, fmt.Sprintf(genScalarStore, bits, bits))
}
