package folder

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

type Reader interface {
	List(space string) (folders []spec.Folder, err error)
	AllocatePath(space string, hint string) (path string, err error)
}

type Writer interface {
	Upsert(specValue spec.Spec, expectedRev *uint64) (folder spec.Folder, err error)
	Remove(space string, key string) error
	PutIcon(image []byte) (reference string, err error)
}

type Reviser interface {
	SetIgnorePatterns(space string, key string, patterns []string) error
	SetState(space string, key string, state spec.State) error
	Move(space string, key string, parent string) error
}

type Port struct {
	Reader
	Writer
	Reviser
}

type port struct {
	imports Imports
}

func New(imports Imports) Port {
	backing := &port{imports: imports}
	return Port{Reader: backing, Writer: backing, Reviser: backing}
}

func (p *port) List(space string) (
	folders []spec.Folder,
	err error,
) {
	result := p.imports.List(space)
	if failure := result.Err(); failure != nil {
		return nil, wit.Error(*failure)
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
	result := p.imports.Upsert(codec.EncodeSpec(specValue), wit.Some(expectedRev))
	if failure := result.Err(); failure != nil {
		return spec.Folder{}, wit.Error(*failure)
	}
	return codec.DecodeFolder(*result.OK()), nil
}

func (p *port) Remove(
	space string,
	key string,
) error {
	return wit.Unit(p.imports.Remove(space, types.FolderKey(key)))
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
		return "", wit.Error(*failure)
	}
	return *result.OK(), nil
}

func (p *port) PutIcon(image []byte) (
	reference string,
	err error,
) {
	result := p.imports.PutIcon(cm.ToList(image))
	if failure := result.Err(); failure != nil {
		return "", wit.Error(*failure)
	}
	return *result.OK(), nil
}

func (p *port) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	return wit.Unit(p.imports.SetIgnorePatterns(space, types.FolderKey(key), cm.ToList(patterns)))
}
