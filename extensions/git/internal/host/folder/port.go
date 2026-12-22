package folder

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type port struct {
	imports  Imports
	observer Observer
}

func NewReader(imports Imports) Reader {
	return &port{imports: imports}
}

func New(
	imports Imports,
	observer Observer,
) (
	reader Reader,
	writer Writer,
	reviser Reviser,
) {
	backing := &port{imports: imports, observer: observer}
	return backing, backing, backing
}

func (p *port) List(space string) (
	folders []spec.Folder,
	err error,
) {
	result := p.imports.List(space)
	if failure := result.Err(); failure != nil {
		return nil, host.Error(*failure)
	}
	return codec.DecodeFolders(*result.OK()), nil
}

func (p *port) Upsert(
	specValue spec.Spec,
	expectedRev *uint64,
) (
	folder spec.Folder,
	err error,
) {
	result := p.imports.Upsert(codec.EncodeSpec(specValue), host.Some(expectedRev))
	if failure := result.Err(); failure != nil {
		return spec.Folder{}, host.Error(*failure)
	}
	folder = codec.DecodeFolder(*result.OK())
	p.observer.Written(folder)
	return folder, nil
}

func (p *port) Remove(
	space string,
	key string,
) error {
	return host.Unit(p.imports.Remove(space, types.FolderKey(key)))
}

func (p *port) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	result := p.imports.AllocatePath(space, hint)
	if failure := result.Err(); failure != nil {
		return "", host.Error(*failure)
	}
	return *result.OK(), nil
}

func (p *port) PutIcon(image []byte) (
	reference string,
	err error,
) {
	result := p.imports.PutIcon(cm.ToList(image))
	if failure := result.Err(); failure != nil {
		return "", host.Error(*failure)
	}
	return *result.OK(), nil
}

func (p *port) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	return host.Unit(p.imports.SetIgnorePatterns(space, types.FolderKey(key), cm.ToList(patterns)))
}
