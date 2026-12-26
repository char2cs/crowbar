package abi

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/assemble"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
)

const (
	genAbiFile   = "abi/abi_witbind.go"
	genTupleFile = "abi/tuple_witbind.go"
	genPrimFile  = "abi/primitive_witbind.go"
)

func genTupleArities(entries []*collect.Entry) (arities []int) {
	for _, entry := range entries {
		if entry.Type.Kind == kind.Tuple && !slices.Contains(arities, len(entry.Type.Elems)) {
			arities = append(arities, len(entry.Type.Elems))
		}
	}
	slices.Sort(arities)
	return arities
}

func genTupleSource(arities []int) string {
	var builder strings.Builder
	for _, arity := range arities {
		params := make([]string, 0, arity)
		var members strings.Builder
		for index := range arity {
			params = append(params, fmt.Sprintf(genTupleParam, index))
			fmt.Fprintf(&members, genTupleMember, index)
		}
		fmt.Fprintf(&builder, genTupleDecl, arity, strings.Join(params, genTupleParamSep)+"", members.String())
	}
	return builder.String()
}

func SupportFiles(
	importBase string,
	entries []*collect.Entry,
) (
	files []spec.File,
	err error,
) {
	imports := assemble.Imports{Base: importBase}
	abi, err := assemble.Assemble(genAbiFile, typing.AbiPackage, genAbiSource, imports)
	if err != nil {
		return nil, err
	}
	files = append(files, abi)
	files, err = genAppendPrimitives(files, entries, imports)
	if err != nil {
		return nil, err
	}
	arities := genTupleArities(entries)
	if len(arities) == 0 {
		return files, nil
	}
	tuples, err := assemble.Assemble(genTupleFile, typing.AbiPackage, genTupleSource(arities), imports)
	if err != nil {
		return nil, err
	}
	return append(files, tuples), nil
}
