package setting

import (
	"cmp"
	"fmt"
	"slices"
)

func New(
	store Store,
	declarations Declarations,
	core []Definition,
) (
	reader Reader,
	writer Writer,
	err error,
) {
	coreDeclared, err := coreDeclarations(core)
	if err != nil {
		return nil, nil, err
	}
	svc := service{store: store, declarations: declarations, core: coreDeclared}
	return svc, svc, nil
}

func coreDeclarations(
	definitions []Definition,
) (
	declared []declaration,
	err error,
) {
	declared = make([]declaration, 0, len(definitions))
	for _, definition := range definitions {
		decl, declareErr := newDeclaration(definition.Key, string(definition.Type), string(definition.Scope), definition.Default)
		if declareErr != nil {
			return nil, declareErr
		}
		if slices.ContainsFunc(declared, sameKey(decl)) {
			return nil, fmt.Errorf("setting %s: declared twice", decl.key)
		}
		declared = append(declared, decl)
	}
	slices.SortFunc(declared, compareDeclarations)
	return declared, nil
}

func sameKey(
	decl declaration,
) func(declaration) bool {
	return func(other declaration) bool { return other.key == decl.key }
}

func compareDeclarations(
	a declaration,
	b declaration,
) int {
	return cmp.Compare(a.key, b.key)
}
