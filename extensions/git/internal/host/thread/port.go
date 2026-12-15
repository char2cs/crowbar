package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/lift"
)

type Port struct {
	imports Imports
}

func New(imports Imports) *Port {
	return &Port{imports: imports}
}

func (p *Port) Create(spec Spec) (
	id string,
	err error,
) {
	result := p.imports.Create(encodeSpec(spec))
	if failure := result.Err(); failure != nil {
		return "", lift.Error(*failure)
	}
	return *result.OK(), nil
}

func (p *Port) List(folder string) (
	listed []Thread,
	err error,
) {
	result := p.imports.List(types.FolderKey(folder))
	if failure := result.Err(); failure != nil {
		return nil, lift.Error(*failure)
	}
	return decodeThreads(*result.OK()), nil
}

func (p *Port) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	result := p.imports.Move(id, types.FolderKey(folder), lift.Some(prepare), lift.SomeText[types.JSON](prepareValues))
	return lift.Unit(result)
}

func (p *Port) Get(id string) (
	thread Thread,
	err error,
) {
	result := p.imports.Get(id)
	if failure := result.Err(); failure != nil {
		return Thread{}, lift.Error(*failure)
	}
	return decodeThread(*result.OK()), nil
}

func (p *Port) Post(
	id string,
	text string,
) error {
	return lift.Unit(p.imports.Post(id, text))
}

func (p *Port) Delete(id string) error {
	return lift.Unit(p.imports.Delete(id))
}
