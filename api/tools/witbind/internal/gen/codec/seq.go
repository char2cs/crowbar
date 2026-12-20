package codec

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
)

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
	w *write.Emitter,
	geometry *layout.Layout,
	e *entry.Entry,
) {
	read, emit := genSequenceCalls(e)
	if e.Lift {
		w.Function(text.SigLiftFlat, e, fmt.Sprintf(text.SeqLiftFlat, read))
		w.Function(text.SigLoadMem, e, fmt.Sprintf(text.SeqLoadMem, read))
		genEmitListRead(w, geometry, e)
	}
	if e.Lower {
		w.Function(text.SigLowerFlat, e, fmt.Sprintf(text.SeqLowerFlat, emit))
		w.Function(text.SigStoreMem, e, fmt.Sprintf(text.SeqStoreMem, emit))
		genEmitListWrite(w, geometry, e)
	}
}

func genSequenceCalls(e *entry.Entry) (
	read string,
	emit string,
) {
	if e.Type.Kind == kind.Primitive {
		return genReadStr, genWriteStr
	}
	if gotype.Key(e.Type.Elem) == genBytesKey {
		return genReadRaw, genWriteRaw
	}
	return fmt.Sprintf(genReadList, e.Key), fmt.Sprintf(genWriteLst, e.Key)
}

func genIsGenericList(e *entry.Entry) bool {
	return e.Type.Kind == kind.List && gotype.Key(e.Type.Elem) != genBytesKey
}

func genEmitListRead(
	w *write.Emitter,
	geometry *layout.Layout,
	e *entry.Entry,
) {
	if !genIsGenericList(e) {
		return
	}
	elem := geometry.Shape(e.Type.Elem)
	w.Emitf(text.ListRead, e.Key, gotype.GoType(e.Type.Elem), elem.Size, gotype.Key(e.Type.Elem))
}

func genEmitListWrite(
	w *write.Emitter,
	geometry *layout.Layout,
	e *entry.Entry,
) {
	if !genIsGenericList(e) {
		return
	}
	elem := geometry.Shape(e.Type.Elem)
	w.Emitf(text.ListWrite, e.Key, gotype.GoType(e.Type.Elem), elem.Size, gotype.Key(e.Type.Elem), elem.Align)
}
