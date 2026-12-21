package codec

import (
	"fmt"
	"strings"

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

const (
	genGroupRecords  = "records"
	genGroupVariants = "variants"
	genGroupScalars  = "scalars"
	genGroupLists    = "lists"
	genGroupForward  = "forward"
	genChunkLines    = 480
	genChunkBase     = "codec"
)

type Part struct {
	Name   string
	Source string
}

type Router interface {
	Lift(owner *model.Interface) string
	Lower(owner *model.Interface) string
}

func Emit(
	q typing.Qual,
	layout *layoutpkg.Layout,
	entries []*collect.Entry,
	router Router,
) (parts []Part) {
	var chunks []*writer.Writer
	for _, group := range genGroups() {
		for _, e := range entries {
			if genGroupOf(e) != group {
				continue
			}
			var rendered writer.Writer
			genEmitCodec(&rendered, q, layout, e, router)
			if len(chunks) == 0 || genLines(chunks[len(chunks)-1])+genLines(&rendered) > genChunkLines {
				chunks = append(chunks, &writer.Writer{})
			}
			chunks[len(chunks)-1].Raw(rendered.String())
		}
	}
	for index, w := range chunks {
		parts = append(parts, Part{Name: genChunkName(index), Source: w.String()})
	}
	return parts
}

func genLines(w *writer.Writer) int {
	return strings.Count(w.String(), "\n")
}

func genChunkName(index int) string {
	if index == 0 {
		return genChunkBase
	}
	return fmt.Sprintf("%s%d", genChunkBase, index+1)
}

func genGroups() []string {
	return []string{genGroupRecords, genGroupVariants, genGroupScalars, genGroupLists, genGroupForward}
}

func genGroupOf(e *collect.Entry) string {
	if e.Foreign {
		return genGroupForward
	}
	if typing.Shared(e.Key) {
		return ""
	}
	switch e.Type.Kind {
	case model.KindList:
		return genGroupLists
	case model.KindRecord, model.KindTuple:
		return genGroupRecords
	case model.KindVariant, model.KindOption, model.KindResult:
		return genGroupVariants
	case model.KindEnum, model.KindFlags, model.KindOwn, model.KindBorrow:
		return genGroupScalars
	}
	return ""
}

func genEmitCodec(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	e *collect.Entry,
	router Router,
) {
	if e.Foreign {
		genEmitForward(w, e, router)
		return
	}
	switch e.Type.Kind {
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
	}
}
