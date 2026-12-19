package setting

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/write"
)

func New(
	store Store,
	declarations read.Declarations,
	core []Definition,
) (
	reader read.Reader,
	writer write.Writer,
	err error,
) {
	coreDeclared, err := coreDeclarations(core)
	if err != nil {
		return nil, nil, err
	}
	resolver := declaration.Resolver{Core: coreDeclared, Source: declarations}
	return read.New(store, declarations, coreDeclared), write.New(store, resolver), nil
}

func coreDeclarations(
	definitions []Definition,
) (
	declared []declaration.Declaration,
	err error,
) {
	declared = make([]declaration.Declaration, 0, len(definitions))
	for _, definition := range definitions {
		decl, declareErr := declaration.New(definition.Key, string(definition.Type), string(definition.Scope), definition.Default)
		if declareErr != nil {
			return nil, declareErr
		}
		if slices.ContainsFunc(declared, sameKey(decl)) {
			return nil, fmt.Errorf("setting %s: declared twice", decl.Key)
		}
		declared = append(declared, decl)
	}
	slices.SortFunc(declared, compareDeclarations)
	return declared, nil
}

func sameKey(
	decl declaration.Declaration,
) func(declaration.Declaration) bool {
	return func(other declaration.Declaration) bool { return other.Key == decl.Key }
}

func compareDeclarations(
	a declaration.Declaration,
	b declaration.Declaration,
) int {
	return cmp.Compare(a.Key, b.Key)
}
