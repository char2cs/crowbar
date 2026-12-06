package witbind

func genEmitCodecs(
	layout *genLayout,
	entries []*genEntry,
) string {
	var w genWriter
	for _, e := range entries {
		genEmitCodec(&w, layout, e)
	}
	return w.String()
}

func genEmitCodec(
	w *genWriter,
	layout *genLayout,
	e *genEntry,
) {
	switch e.Type.Kind {
	case WitKindPrimitive:
		genEmitPrimitiveKind(w, layout, e)
	case WitKindList:
		genEmitSequence(w, layout, e)
	case WitKindRecord, WitKindTuple:
		genEmitRecord(w, layout, e)
	case WitKindVariant, WitKindOption, WitKindResult:
		genEmitVariant(w, layout, e)
	case WitKindEnum:
		genEmitEnum(w, e)
	case WitKindFlags:
		genEmitFlags(w, e)
	case WitKindOwn, WitKindBorrow:
		genEmitHandle(w, e)
	case WitKindNamed, WitKindAlias, WitKindResource:
		return
	}
}

func genEmitPrimitiveKind(
	w *genWriter,
	layout *genLayout,
	e *genEntry,
) {
	prim, found := genPrimOf(e.Type.Name)
	if !found {
		genEmitSequence(w, layout, e)
		return
	}
	genEmitPrimitive(w, e, prim)
}
