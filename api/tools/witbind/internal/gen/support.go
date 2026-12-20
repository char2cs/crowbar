package gen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/host"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genAbiFile   = "abi_witbind.go"
	genTupleFile = "tuple_witbind.go"
	genCodecFile = "codec_witbind.go"
	genWorldFile = "world_witbind.go"
	genGoSuffix  = "_witbind.go"
)

func genTupleArities(entries []*entry.Entry) (arities []int) {
	for _, item := range entries {
		if item.Type.Kind == kind.Tuple && !slices.Contains(arities, len(item.Type.Elems)) {
			arities = append(arities, len(item.Type.Elems))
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
			params = append(params, fmt.Sprintf(text.TupleParam, index))
			fmt.Fprintf(&members, text.TupleMember, index)
		}
		fmt.Fprintf(&builder, text.TupleDecl, arity, strings.Join(params, text.TupleParamSep)+"", members.String())
	}
	return builder.String()
}

func genSupportFiles(
	pkg string,
	entries []*entry.Entry,
) (
	files []spec.File,
	err error,
) {
	abi, err := genAssemble(genAbiFile, pkg, text.AbiSource)
	if err != nil {
		return nil, err
	}
	files = append(files, abi)
	arities := genTupleArities(entries)
	if len(arities) == 0 {
		return files, nil
	}
	tuples, err := genAssemble(genTupleFile, pkg, genTupleSource(arities))
	if err != nil {
		return nil, err
	}
	return append(files, tuples), nil
}

func genEmitWorld(
	scope *collect.Scope,
	impls []*model.Interface,
) string {
	var imports, bindings, creates, closes, links strings.Builder
	for _, iface := range impls {
		fmt.Fprintf(&imports, text.WorldImportField, gotype.Exported(iface.Name), gotype.Exported(iface.Name))
	}
	for _, iface := range scope.Imports {
		name := gotype.Exported(iface.Name)
		field := gotype.Local(iface.Name)
		fmt.Fprintf(&bindings, text.WorldBindingField, field, name)
		fmt.Fprintf(&creates, text.WorldCreate, field, name)
		fmt.Fprintf(&closes, text.WorldClose, field)
		fmt.Fprintf(&links, text.WorldLink, field, name, genWorldImplArgOf(iface))
	}
	return fmt.Sprintf(text.WorldHead, imports.String(), bindings.String(), creates.String(), closes.String(), links.String())
}

func genWorldImplArgOf(iface *model.Interface) string {
	if !host.HasImpl(iface) {
		return ""
	}
	return fmt.Sprintf(text.WorldImplArg, gotype.Exported(iface.Name))
}
