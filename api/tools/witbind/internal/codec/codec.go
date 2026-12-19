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
	genChunkLines    = 450
)

type Part struct {
	Group  string
	Source string
}

func Emit(
	q typing.Qual,
	layout *layoutpkg.Layout,
	entries []*collect.Entry,
) (parts []Part) {
	chunks := make(map[string][]*writer.Writer)
	for _, e := range entries {
		group := genGroupOf(e)
		if group == "" {
			continue
		}
		list := chunks[group]
		if len(list) == 0 || genLines(list[len(list)-1]) >= genChunkLines {
			list = append(list, &writer.Writer{})
			chunks[group] = list
		}
		genEmitCodec(list[len(list)-1], q, layout, e)
	}
	for _, group := range genGroups() {
		for index, w := range chunks[group] {
			parts = append(parts, Part{Group: genChunkName(group, index), Source: w.String()})
		}
	}
	return parts
}

func genLines(w *writer.Writer) int {
	return strings.Count(w.String(), "\n")
}

func genChunkName(
	group string,
	index int,
) string {
	if index == 0 {
		return group
	}
	return fmt.Sprintf("%s%d", group, index+1)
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
	case model.KindPrimitive, model.KindNamed, model.KindAlias, model.KindResource:
		return ""
	}
	return ""
}

func genEmitCodec(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	e *collect.Entry,
) {
	if e.Foreign {
		genEmitForward(w, e)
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
	case model.KindPrimitive, model.KindNamed, model.KindAlias, model.KindResource:
		return
	}
}
