package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	"github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/guest/handover"
	"github.com/char2cs/crowbar/extensions/guest/wit"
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
		return "", wit.Error(p.imports.Release, *failure)
	}
	return handover.Text(p.imports.Release, *result.OK()), nil
}

func (p *port) List(folder string) (
	listed []state.Thread,
	err error,
) {
	result := p.imports.List(types.FolderKey(folder))
	if failure := result.Err(); failure != nil {
		return nil, wit.Error(p.imports.Release, *failure)
	}
	return codec.DecodeThreads(p.imports.Release, *result.OK()), nil
}

func (p *port) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	result := p.imports.Move(id, types.FolderKey(folder), wit.Some(prepare), wit.SomeText[types.JSON](prepareValues))
	return wit.Unit(p.imports.Release, result)
}

func (p *port) Get(id string) (
	thread state.Thread,
	err error,
) {
	result := p.imports.Get(id)
	if failure := result.Err(); failure != nil {
		return state.Thread{}, wit.Error(p.imports.Release, *failure)
	}
	return codec.DecodeThread(p.imports.Release, *result.OK()), nil
}

func (p *port) Post(
	id string,
	text string,
) error {
	return wit.Unit(p.imports.Release, p.imports.Post(id, text))
}

func (p *port) Delete(id string) error {
	return wit.Unit(p.imports.Release, p.imports.Delete(id))
}
