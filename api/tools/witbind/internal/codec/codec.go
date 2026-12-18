package codec

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/handle"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/record"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/scalar"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/sequence"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/variant"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

func Emit(
	q typing.Qual,
	layout *layoutpkg.Layout,
	entries []*collect.Entry,
) string {
	var w writer.Writer
	for _, e := range entries {
		if e.Foreign {
			genEmitForward(&w, e)
			continue
		}
		genEmitCodec(&w, q, layout, e)
	}
	return w.String()
}

func genEmitCodec(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	e *collect.Entry,
) {
	switch e.Type.Kind {
	case model.KindPrimitive:
		genEmitPrimitiveKind(w, q, layout, e)
	case model.KindList:
		sequence.Emit(w, q, layout, e)
	case model.KindRecord, model.KindTuple:
		record.Emit(w, layout, e)
	case model.KindVariant, model.KindOption, model.KindResult:
		variant.Emit(w, layout, e)
	case model.KindEnum:
		scalar.EmitEnum(w, e)
	case model.KindFlags:
		scalar.EmitFlags(w, e)
	case model.KindOwn, model.KindBorrow:
		handle.Emit(w, e)
	case model.KindNamed, model.KindAlias, model.KindResource:
		return
	}
}

func genEmitPrimitiveKind(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	e *collect.Entry,
) {
	prim, found := typing.PrimOf(e.Type.Name)
	if !found {
		sequence.Emit(w, q, layout, e)
		return
	}
	scalar.EmitPrimitive(w, e, prim)
}
