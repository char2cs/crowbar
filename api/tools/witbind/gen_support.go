package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	genAbiFile   = "abi_witbind.go"
	genTupleFile = "tuple_witbind.go"
	genCodecFile = "codec_witbind.go"
	genWorldFile = "world_witbind.go"
	genGoSuffix  = "_witbind.go"
)

func genTupleArities(entries []*genEntry) (arities []int) {
	for _, entry := range entries {
		if entry.Type.Kind == WitKindTuple && !slices.Contains(arities, len(entry.Type.Elems)) {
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

func genSupportFiles(
	pkg string,
	entries []*genEntry,
) (
	files []GenFile,
	err error,
) {
	abi, err := genAssemble(genAbiFile, pkg, genAbiSource)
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
	scope *genScope,
	impls []*WitInterface,
) string {
	var imports, bindings, creates, closes, links strings.Builder
	for _, iface := range impls {
		fmt.Fprintf(&imports, genWorldImportField, genExported(iface.Name), genExported(iface.Name))
	}
	for _, iface := range scope.Imports {
		name := genExported(iface.Name)
		field := genLocal(iface.Name)
		fmt.Fprintf(&bindings, genWorldBindingField, field, name)
		fmt.Fprintf(&creates, genWorldCreate, field, name)
		fmt.Fprintf(&closes, genWorldClose, field)
		fmt.Fprintf(&links, genWorldLink, field, name, genWorldImplArgOf(iface))
	}
	return fmt.Sprintf(genWorldHead, imports.String(), bindings.String(), creates.String(), closes.String(), links.String())
}

func genWorldImplArgOf(iface *WitInterface) string {
	if !genHasImpl(iface) {
		return ""
	}
	return fmt.Sprintf(genWorldImplArg, genExported(iface.Name))
}
