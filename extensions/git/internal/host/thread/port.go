package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/state"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

type Port interface {
	Create(spec state.Spec) (id string, err error)
	List(folder string) (listed []state.Thread, err error)
	Move(id string, folder string, prepare *string, prepareValues *string) error
	Get(id string) (thread state.Thread, err error)
	Post(id string, text string) error
	Delete(id string) error
	Running(folder string) (running bool, err error)
}

type port struct {
	imports Imports
}

func New(imports Imports) Port {
	return &port{imports: imports}
}

func (p *port) Create(spec state.Spec) (
	id string,
	err error,
) {
	result := p.imports.Create(codec.EncodeSpec(spec))
	if failure := result.Err(); failure != nil {
		return "", wit.Error(*failure)
	}
	return *result.OK(), nil
}

func (p *port) List(folder string) (
	listed []state.Thread,
	err error,
) {
	result := p.imports.List(types.FolderKey(folder))
	if failure := result.Err(); failure != nil {
		return nil, wit.Error(*failure)
	}
	return codec.DecodeThreads(*result.OK()), nil
}

func (p *port) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	result := p.imports.Move(id, types.FolderKey(folder), wit.Some(prepare), wit.SomeText[types.JSON](prepareValues))
	return wit.Unit(result)
}

func (p *port) Get(id string) (
	thread state.Thread,
	err error,
) {
	result := p.imports.Get(id)
	if failure := result.Err(); failure != nil {
		return state.Thread{}, wit.Error(*failure)
	}
	return codec.DecodeThread(*result.OK()), nil
}

func (p *port) Post(
	id string,
	text string,
) error {
	return wit.Unit(p.imports.Post(id, text))
}

func (p *port) Delete(id string) error {
	return wit.Unit(p.imports.Delete(id))
}
