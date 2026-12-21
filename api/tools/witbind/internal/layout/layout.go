package layout

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
)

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

type Layout struct {
	memo map[*model.Type]Shape
}

func New() *Layout {
	return &Layout{memo: make(map[*model.Type]Shape)}
}

func genAlignUp(
	n int,
	align int,
) int {
	return (n + align - 1) / align * align
}

func DiscWidth(cases int) int {
	if cases <= genSmallDiscLimit {
		return typing.Width8
	}
	if cases <= genMediumDiscLimit {
		return typing.Width16
	}
	return typing.Width32
}

func FlagsWidth(labels int) int {
	if labels <= genByteFlagLimit {
		return typing.Width8
	}
	if labels <= genShortFlagLimit {
		return typing.Width16
	}
	return typing.Width32
}

func (l *Layout) Shape(t *model.Type) (shape Shape) {
	t = typing.Resolve(t)
	if cached, found := l.memo[t]; found {
		return cached
	}
	shape = l.compute(t)
	l.memo[t] = shape
	return shape
}

func (l *Layout) compute(t *model.Type) Shape {
	switch t.Kind {
	case model.KindPrimitive:
		return genPrimitiveShape(t.Name)
	case model.KindList:
		return Shape{Size: genSeqSize, Align: genSeqAlign, Flat: genSeqFlat}
	case model.KindRecord:
		return l.recordShape(t)
	case model.KindTuple:
		_, shape := l.Offsets(t.Elems)
		return shape
	case model.KindVariant, model.KindOption, model.KindResult:
		return l.Variant(t).Shape
	case model.KindEnum:
		return genScalarShape(DiscWidth(len(t.Labels)))
	case model.KindFlags:
		return genScalarShape(FlagsWidth(len(t.Labels)))
	case model.KindNamed, model.KindAlias, model.KindResource, model.KindOwn, model.KindBorrow:
		return genScalarShape(genHandleSize)
	}
	return genScalarShape(genHandleSize)
}

func genScalarShape(width int) Shape {
	return Shape{Size: width, Align: width, Flat: 1}
}

func genPrimitiveShape(name string) Shape {
	if prim, found := typing.PrimOf(name); found {
		return genScalarShape(prim.Width)
	}
	return Shape{Size: genSeqSize, Align: genSeqAlign, Flat: genSeqFlat}
}

func (l *Layout) recordShape(t *model.Type) Shape {
	var types []*model.Type
	for _, field := range t.Fields {
		types = append(types, field.Type)
	}
	_, shape := l.Offsets(types)
	return shape
}

func (l *Layout) Offsets(types []*model.Type) (
	offsets []int,
	shape Shape,
) {
	shape.Align = 1
	for _, current := range types {
		member := l.Shape(current)
		shape.Size = genAlignUp(shape.Size, member.Align)
		offsets = append(offsets, shape.Size)
		shape.Size += member.Size
		shape.Align = max(shape.Align, member.Align)
		shape.Flat += member.Flat
	}
	shape.Size = genAlignUp(shape.Size, shape.Align)
	return offsets, shape
}

func (l *Layout) Variant(t *model.Type) (layout Variant) {
	t = typing.Resolve(t)
	cases := typing.CasesOf(t)
	layout.Disc = DiscWidth(len(cases))
	maxAlign := 1
	maxSize := 0
	for _, current := range cases {
		if current.Payload == nil {
			continue
		}
		payload := l.Shape(current.Payload)
		maxAlign = max(maxAlign, payload.Align)
		maxSize = max(maxSize, payload.Size)
		layout.Joined = max(layout.Joined, payload.Flat)
	}
	layout.PayloadOffset = genAlignUp(layout.Disc, maxAlign)
	align := max(layout.Disc, maxAlign)
	layout.Shape = Shape{
		Size:  genAlignUp(layout.PayloadOffset+maxSize, align),
		Align: align,
		Flat:  1 + layout.Joined,
	}
	return layout
}
