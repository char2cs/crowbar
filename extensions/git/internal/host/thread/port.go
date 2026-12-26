package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

type port struct {
	imports Imports
}

func New(imports Imports) (
	writer Writer,
	reader Reader,
	mover Mover,
) {
	backing := &port{imports: imports}
	return backing, backing, backing
}

func (p *port) Create(spec state.Spec) (
	id string,
	err error,
) {
	result := p.imports.Create(codec.EncodeSpec(spec))
	if failure := result.Err(); failure != nil {
		return "", host.Error(p.imports.Release, *failure)
	}
	return handover.Text(p.imports.Release, *result.OK()), nil
}

func (p *port) List(folder string) (
	listed []state.Thread,
	err error,
) {
	result := p.imports.List(types.FolderKey(folder))
	if failure := result.Err(); failure != nil {
		return nil, host.Error(p.imports.Release, *failure)
	}
	return codec.DecodeThreads(p.imports.Release, *result.OK()), nil
}

func (p *port) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	result := p.imports.Move(id, types.FolderKey(folder), host.Some(prepare), host.SomeText[types.JSON](prepareValues))
	return host.Unit(p.imports.Release, result)
}

func (p *port) Get(id string) (
	thread state.Thread,
	err error,
) {
	result := p.imports.Get(id)
	if failure := result.Err(); failure != nil {
		return state.Thread{}, host.Error(p.imports.Release, *failure)
	}
	return codec.DecodeThread(p.imports.Release, *result.OK()), nil
}

func (p *port) Post(
	id string,
	text string,
) error {
	return host.Unit(p.imports.Release, p.imports.Post(id, text))
}

func (p *port) Delete(id string) error {
	return host.Unit(p.imports.Release, p.imports.Delete(id))
}
