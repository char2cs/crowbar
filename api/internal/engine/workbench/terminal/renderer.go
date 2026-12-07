package terminal

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

type renderer struct {
	build func(
		cols int,
		rows int,
		scrollbackLines int,
	) (
		model.TerminalModel,
		model.Serializer,
	)
}

func (r renderer) NewScreen(
	cols int,
	rows int,
	scrollbackLines int,
) (
	screen session.Screen,
	serializer session.Serializer,
) {
	terminalModel, built := r.build(cols, rows, scrollbackLines)
	screen = session.Screen{
		Input:     &wrappedModel{TerminalModel: terminalModel},
		Geometry:  terminalModel.Geometry,
		Resources: terminalModel.Resources,
	}
	return screen, wrappedSerializer{inner: built}
}

func (renderer) NewEmitter() session.Emitter {
	return wrappedEmitter{inner: model.NewDiffEmitter()}
}

func (renderer) GridBytes(
	cols int,
	rows int,
) int64 {
	return model.EmitterGridBytes(cols, rows)
}
