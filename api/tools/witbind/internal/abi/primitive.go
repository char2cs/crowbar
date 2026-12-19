package abi

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/assemble"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/scalar"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/sequence"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

func genPrimitiveEntries(entries []*collect.Entry) []*collect.Entry {
	merged := make(map[string]*collect.Entry)
	for _, entry := range entries {
		if !typing.Shared(entry.Key) {
			continue
		}
		current := merged[entry.Key]
		if current == nil {
			current = &collect.Entry{Type: entry.Type, Key: entry.Key, Go: entry.Go}
			merged[entry.Key] = current
		}
		current.Lift = current.Lift || entry.Lift
		current.Lower = current.Lower || entry.Lower
	}
	sorted := make([]*collect.Entry, 0, len(merged))
	for _, entry := range merged {
		sorted = append(sorted, entry)
	}
	slices.SortFunc(sorted, func(left *collect.Entry, right *collect.Entry) int {
		return strings.Compare(left.Key, right.Key)
	})
	return sorted
}

func genPrimitiveSource(entries []*collect.Entry) string {
	var w writer.Writer
	for _, entry := range entries {
		prim, found := typing.PrimOf(entry.Type.Name)
		if !found {
			sequence.Emit(&w, typing.Qual{}, nil, entry)
			continue
		}
		scalar.EmitPrimitive(&w, entry, prim)
	}
	return strings.ReplaceAll(w.String(), Package+".", "")
}

func genAppendPrimitives(
	files []assemble.File,
	entries []*collect.Entry,
	imports assemble.Imports,
) (
	result []assemble.File,
	err error,
) {
	primitives := genPrimitiveEntries(entries)
	if len(primitives) == 0 {
		return files, nil
	}
	file, err := assemble.Assemble(genPrimFile, Package, genPrimitiveSource(primitives), imports)
	if err != nil {
		return nil, err
	}
	return append(files, file), nil
}
