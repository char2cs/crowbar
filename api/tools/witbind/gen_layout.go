package witbind

const (
	genSmallDiscLimit  = 256
	genMediumDiscLimit = 65536
	genByteFlagLimit   = 8
	genShortFlagLimit  = 16
	genSeqSize         = 8
	genSeqAlign        = 4
	genSeqFlat         = 2
	genHandleSize      = 4
)

type genLayout struct {
	memo map[*WitType]genShape
}

func newGenLayout() *genLayout {
	return &genLayout{memo: make(map[*WitType]genShape)}
}

func genAlignUp(
	n int,
	align int,
) int {
	return (n + align - 1) / align * align
}

func genDiscWidth(cases int) int {
	if cases <= genSmallDiscLimit {
		return genWidth8
	}
	if cases <= genMediumDiscLimit {
		return genWidth16
	}
	return genWidth32
}

func genFlagsWidth(labels int) int {
	if labels <= genByteFlagLimit {
		return genWidth8
	}
	if labels <= genShortFlagLimit {
		return genWidth16
	}
	return genWidth32
}

func (l *genLayout) shape(t *WitType) (shape genShape) {
	t = genResolve(t)
	if cached, found := l.memo[t]; found {
		return cached
	}
	shape = l.compute(t)
	l.memo[t] = shape
	return shape
}

func (l *genLayout) compute(t *WitType) genShape {
	switch t.Kind {
	case WitKindPrimitive:
		return genPrimitiveShape(t.Name)
	case WitKindList:
		return genShape{Size: genSeqSize, Align: genSeqAlign, Flat: genSeqFlat}
	case WitKindRecord:
		return l.recordShape(t)
	case WitKindTuple:
		_, shape := l.offsets(t.Elems)
		return shape
	case WitKindVariant, WitKindOption, WitKindResult:
		return l.variant(t).Shape
	case WitKindEnum:
		return genScalarShape(genDiscWidth(len(t.Labels)))
	case WitKindFlags:
		return genScalarShape(genFlagsWidth(len(t.Labels)))
	case WitKindNamed, WitKindAlias, WitKindResource, WitKindOwn, WitKindBorrow:
		return genScalarShape(genHandleSize)
	}
	return genScalarShape(genHandleSize)
}

func genScalarShape(width int) genShape {
	return genShape{Size: width, Align: width, Flat: 1}
}

func genPrimitiveShape(name string) genShape {
	if prim, found := genPrimOf(name); found {
		return genScalarShape(prim.Width)
	}
	return genShape{Size: genSeqSize, Align: genSeqAlign, Flat: genSeqFlat}
}

func (l *genLayout) recordShape(t *WitType) genShape {
	var types []*WitType
	for _, field := range t.Fields {
		types = append(types, field.Type)
	}
	_, shape := l.offsets(types)
	return shape
}

func (l *genLayout) offsets(types []*WitType) (
	offsets []int,
	shape genShape,
) {
	shape.Align = 1
	for _, current := range types {
		member := l.shape(current)
		shape.Size = genAlignUp(shape.Size, member.Align)
		offsets = append(offsets, shape.Size)
		shape.Size += member.Size
		shape.Align = max(shape.Align, member.Align)
		shape.Flat += member.Flat
	}
	shape.Size = genAlignUp(shape.Size, shape.Align)
	return offsets, shape
}

func (l *genLayout) variant(t *WitType) (layout genVariantLayout) {
	t = genResolve(t)
	cases := genCasesOf(t)
	layout.Disc = genDiscWidth(len(cases))
	maxAlign := 1
	maxSize := 0
	for _, current := range cases {
		if current.Payload == nil {
			continue
		}
		payload := l.shape(current.Payload)
		maxAlign = max(maxAlign, payload.Align)
		maxSize = max(maxSize, payload.Size)
		layout.Joined = max(layout.Joined, payload.Flat)
	}
	layout.PayloadOffset = genAlignUp(layout.Disc, maxAlign)
	align := max(layout.Disc, maxAlign)
	layout.Shape = genShape{
		Size:  genAlignUp(layout.PayloadOffset+maxSize, align),
		Align: align,
		Flat:  1 + layout.Joined,
	}
	return layout
}
