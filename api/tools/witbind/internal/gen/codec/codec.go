package codec

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/handle"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/record"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/scalar"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/sequence"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/variant"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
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

func Emit(
	q typing.Qual,
	layout *layoutpkg.Layout,
	entries []*collect.Entry,
	router Router,
) (parts []Part) {
	var chunks []*writer.Writer
	for _, group := range genGroups() {
		chunks = genAppendGroup(chunks, group, q, layout, entries, router)
	}
	for index, w := range chunks {
		parts = append(parts, Part{Name: genChunkName(index), Source: w.String()})
	}
	return parts
}

func genAppendGroup(
	chunks []*writer.Writer,
	group string,
	q typing.Qual,
	layout *layoutpkg.Layout,
	entries []*collect.Entry,
	router Router,
) []*writer.Writer {
	for _, e := range entries {
		if genGroupOf(e) == group {
			chunks = genAppendEntry(chunks, q, layout, e, router)
		}
	}
	return chunks
}

func genAppendEntry(
	chunks []*writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	e *collect.Entry,
	router Router,
) []*writer.Writer {
	var rendered writer.Writer
	genEmitCodec(&rendered, q, layout, e, router)
	if len(chunks) == 0 || genLines(chunks[len(chunks)-1])+genLines(&rendered) > genChunkLines {
		chunks = append(chunks, &writer.Writer{})
	}
	chunks[len(chunks)-1].Raw(rendered.String())
	return chunks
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
	case kind.List:
		return genGroupLists
	case kind.Record, kind.Tuple:
		return genGroupRecords
	case kind.Variant, kind.Option, kind.Result:
		return genGroupVariants
	case kind.Enum, kind.Flags, kind.Own, kind.Borrow:
		return genGroupScalars
	case kind.Primitive, kind.Named, kind.Alias, kind.Resource:
		return ""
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
	case kind.List:
		sequence.Emit(w, q, layout, e)
	case kind.Record, kind.Tuple:
		record.Emit(w, layout, e)
	case kind.Variant, kind.Option, kind.Result:
		variant.Emit(w, layout, e)
	case kind.Enum:
		scalar.EmitEnum(w, e)
	case kind.Flags:
		scalar.EmitFlags(w, e)
	case kind.Own, kind.Borrow:
		handle.Emit(w, e)
	case kind.Primitive, kind.Named, kind.Alias, kind.Resource:
		return
	}
}
