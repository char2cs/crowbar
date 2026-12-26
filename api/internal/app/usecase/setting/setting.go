package setting

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
)

func New(
	store Store,
	installed reading.Installations,
	declarations reading.Declarations,
	core []Definition,
) (
	reader reading.Reader,
	writer writing.Writer,
	err error,
) {
	coreDeclared, err := coreDeclarations(core)
	if err != nil {
		return nil, nil, err
	}
	resolver := settingdeclaration.Resolver{Core: coreDeclared, Source: declarations}
	return reading.New(store, installed, declarations, coreDeclared), writing.New(store, resolver), nil
}

func coreDeclarations(
	definitions []Definition,
) (
	declared []settingdeclaration.Declaration,
	err error,
) {
	declared = make([]settingdeclaration.Declaration, 0, len(definitions))
	for _, definition := range definitions {
		decl, declareErr := settingdeclaration.New(definition.Key, string(definition.Type), string(definition.Scope), definition.Default)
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
	decl settingdeclaration.Declaration,
) func(settingdeclaration.Declaration) bool {
	return func(other settingdeclaration.Declaration) bool { return other.Key == decl.Key }
}

func compareDeclarations(
	a settingdeclaration.Declaration,
	b settingdeclaration.Declaration,
) int {
	return cmp.Compare(a.Key, b.Key)
}
