package witbind

import "fmt"

const (
	genBytesKey = "U8"
	genReadStr  = "a.readString(base, count)"
	genWriteStr = "a.writeString(v)"
	genReadRaw  = "a.readBytes(base, count)"
	genWriteRaw = "a.writeBytes(v)"
	genReadList = "readList%s(a, base, count)"
	genWriteLst = "writeList%s(a, v)"
)

func genEmitSequence(
	w *genWriter,
	layout *genLayout,
	e *genEntry,
) {
	read, write := genSequenceCalls(e)
	if e.Lift {
		w.function(genSigLiftFlat, e, fmt.Sprintf(genSeqLiftFlat, read))
		w.function(genSigLoadMem, e, fmt.Sprintf(genSeqLoadMem, read))
		genEmitListRead(w, layout, e)
	}
	if e.Lower {
		w.function(genSigLowerFlat, e, fmt.Sprintf(genSeqLowerFlat, write))
		w.function(genSigStoreMem, e, fmt.Sprintf(genSeqStoreMem, write))
		genEmitListWrite(w, layout, e)
	}
}

func genSequenceCalls(e *genEntry) (
	read string,
	write string,
) {
	if e.Type.Kind == WitKindPrimitive {
		return genReadStr, genWriteStr
	}
	if genKey(e.Type.Elem) == genBytesKey {
		return genReadRaw, genWriteRaw
	}
	return fmt.Sprintf(genReadList, e.Key), fmt.Sprintf(genWriteLst, e.Key)
}

func genIsGenericList(e *genEntry) bool {
	return e.Type.Kind == WitKindList && genKey(e.Type.Elem) != genBytesKey
}

func genEmitListRead(
	w *genWriter,
	layout *genLayout,
	e *genEntry,
) {
	if !genIsGenericList(e) {
		return
	}
	elem := layout.shape(e.Type.Elem)
	w.emitf(genListRead, e.Key, genGoType(e.Type.Elem), elem.Size, genKey(e.Type.Elem))
}

func genEmitListWrite(
	w *genWriter,
	layout *genLayout,
	e *genEntry,
) {
	if !genIsGenericList(e) {
		return
	}
	elem := layout.shape(e.Type.Elem)
	w.emitf(genListWrite, e.Key, genGoType(e.Type.Elem), elem.Size, genKey(e.Type.Elem), elem.Align)
}
