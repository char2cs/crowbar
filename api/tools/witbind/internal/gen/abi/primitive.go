package abi

import (
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/assemble"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/scalar"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/sequence"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
)

func genPrimitiveEntries(entries []*collect.Entry) (primitives []*collect.Entry) {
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
	return slices.SortedFunc(maps.Values(merged), genCompareEntries)
}

func genCompareEntries(
	left *collect.Entry,
	right *collect.Entry,
) int {
	return strings.Compare(left.Key, right.Key)
}

func genPrimitiveSource(
	entries []*collect.Entry,
) (
	source string,
) {
	w := writer.NewLocal()
	for _, entry := range entries {
		genEmitPrimitive(w, entry)
	}
	return w.String()
}

func genEmitPrimitive(
	w *writer.Writer,
	entry *collect.Entry,
) {
	prim, found := typing.PrimOfLocal(entry.Type.Name)
	if !found {
		sequence.EmitString(w, entry)
		return
	}
	scalar.EmitPrimitive(w, entry, prim)
}

func genAppendPrimitives(
	files []spec.File,
	entries []*collect.Entry,
	imports assemble.Imports,
) (
	result []spec.File,
	err error,
) {
	primitives := genPrimitiveEntries(entries)
	if len(primitives) == 0 {
		return files, nil
	}
	file, err := assemble.Assemble(genPrimFile, typing.AbiPackage, genPrimitiveSource(primitives), imports)
	if err != nil {
		return nil, err
	}
	return append(files, file), nil
}
