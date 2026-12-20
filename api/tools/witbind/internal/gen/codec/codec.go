package codec

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
)

func EmitCodecs(
	geometry *layout.Layout,
	entries []*entry.Entry,
) string {
	var w write.Emitter
	for _, e := range entries {
		genEmitCodec(&w, geometry, e)
	}
	return w.String()
}

func genEmitCodec(
	w *write.Emitter,
	geometry *layout.Layout,
	e *entry.Entry,
) {
	switch e.Type.Kind {
	case kind.Primitive:
		genEmitPrimitiveKind(w, geometry, e)
	case kind.List:
		genEmitSequence(w, geometry, e)
	case kind.Record, kind.Tuple:
		genEmitRecord(w, geometry, e)
	case kind.Variant, kind.Option, kind.Result:
		genEmitVariant(w, geometry, e)
	case kind.Enum:
		genEmitEnum(w, e)
	case kind.Flags:
		genEmitFlags(w, e)
	case kind.Own, kind.Borrow:
		genEmitHandle(w, e)
	case kind.Named, kind.Alias, kind.Resource:
		return
	}
}

func genEmitPrimitiveKind(
	w *write.Emitter,
	geometry *layout.Layout,
	e *entry.Entry,
) {
	prim, found := gotype.PrimOf(e.Type.Name)
	if !found {
		genEmitSequence(w, geometry, e)
		return
	}
	genEmitPrimitive(w, e, prim)
}
