package folder

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

type Port struct {
	imports Imports
}

func New(imports Imports) *Port {
	return &Port{imports: imports}
}

func (p *Port) List(space string) (
	folders []Folder,
	err error,
) {
	result := p.imports.List(space)
	if failure := result.Err(); failure != nil {
		return nil, decodeError(*failure)
	}
	return decodeFolders(*result.OK()), nil
}

func (p *Port) Upsert(
	spec Spec,
	expectedRev *uint64,
) (
	folder Folder,
	err error,
) {
	result := p.imports.Upsert(encodeSpec(spec), some(expectedRev))
	if failure := result.Err(); failure != nil {
		return Folder{}, decodeError(*failure)
	}
	return decodeFolder(*result.OK()), nil
}

func (p *Port) Remove(
	space string,
	key string,
) error {
	return unitError(p.imports.Remove(space, types.FolderKey(key)))
}

func (p *Port) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	result := p.imports.AllocatePath(space, hint)
	if failure := result.Err(); failure != nil {
		return "", decodeError(*failure)
	}
	return *result.OK(), nil
}

func (p *Port) PutIcon(image []byte) (
	reference string,
	err error,
) {
	result := p.imports.PutIcon(cm.ToList(image))
	if failure := result.Err(); failure != nil {
		return "", decodeError(*failure)
	}
	return *result.OK(), nil
}

func (p *Port) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	return unitError(p.imports.SetIgnorePatterns(space, types.FolderKey(key), cm.ToList(patterns)))
}
