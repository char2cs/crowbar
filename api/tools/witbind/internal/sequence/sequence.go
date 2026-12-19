package sequence

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

const (
	genBytesKey = "U8"
	genReadStr  = "a.ReadString(base, count)"
	genWriteStr = "a.WriteString(v)"
	genReadRaw  = "a.ReadBytes(base, count)"
	genWriteRaw = "a.WriteBytes(v)"
	genReadList = "readList%s(a, base, count)"
	genWriteLst = "writeList%s(a, v)"
)

func Emit(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	e *collect.Entry,
) {
	read, write := genSequenceCalls(e)
	if e.Lift {
		genEmitLift(w, e, read)
		genEmitListRead(w, q, layout, e)
	}
	if e.Lower {
		genEmitLower(w, e, write)
		genEmitListWrite(w, q, layout, e)
	}
}

func EmitString(
	w *writer.Writer,
	e *collect.Entry,
) {
	if e.Lift {
		genEmitLift(w, e, genReadStr)
	}
	if e.Lower {
		genEmitLower(w, e, genWriteStr)
	}
}

func genEmitLift(
	w *writer.Writer,
	e *collect.Entry,
	read string,
) {
	w.Function(writer.SigLiftFlat, e, fmt.Sprintf(genSeqLiftFlat, read))
	w.Function(writer.SigLoadMem, e, fmt.Sprintf(genSeqLoadMem, read))
}

func genEmitLower(
	w *writer.Writer,
	e *collect.Entry,
	write string,
) {
	w.Function(writer.SigLowerFlat, e, fmt.Sprintf(genSeqLowerFlat, write))
	w.Function(writer.SigStoreMem, e, fmt.Sprintf(genSeqStoreMem, write))
}

func genSequenceCalls(e *collect.Entry) (
	read string,
	write string,
) {
	if e.Type.Kind == model.KindPrimitive {
		return genReadStr, genWriteStr
	}
	if typing.Key(e.Type.Elem) == genBytesKey {
		return genReadRaw, genWriteRaw
	}
	return fmt.Sprintf(genReadList, e.Key), fmt.Sprintf(genWriteLst, e.Key)
}

func genIsGenericList(e *collect.Entry) bool {
	return e.Type.Kind == model.KindList && typing.Key(e.Type.Elem) != genBytesKey
}

func genEmitListRead(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	e *collect.Entry,
) {
	if !genIsGenericList(e) {
		return
	}
	elem := layout.Shape(e.Type.Elem)
	w.Emitf(genListRead, e.Key, typing.GoType(q, e.Type.Elem), elem.Size, typing.Call(typing.OpLoadMem, typing.Key(e.Type.Elem)))
}

func genEmitListWrite(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	e *collect.Entry,
) {
	if !genIsGenericList(e) {
		return
	}
	elem := layout.Shape(e.Type.Elem)
	w.Emitf(genListWrite, e.Key, typing.GoType(q, e.Type.Elem), elem.Size, typing.Call(typing.OpStoreMem, typing.Key(e.Type.Elem)), elem.Align)
}
