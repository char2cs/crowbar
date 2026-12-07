package terminal

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

type wrappedEmitter struct {
	inner *model.DiffEmitter
}

func (w wrappedEmitter) Invalidate() {
	w.inner.Invalidate()
}

func (w wrappedEmitter) Prime(
	screen session.Screen,
) {
	if wrapped, ok := screen.Input.(*wrappedModel); ok {
		w.inner.Prime(wrapped.TerminalModel)
	}
}

func (w wrappedEmitter) Emit(
	screen session.Screen,
) (
	data []byte,
	needKeyframe bool,
) {
	wrapped, ok := screen.Input.(*wrappedModel)
	if !ok {
		return nil, true
	}
	return w.inner.Emit(wrapped.TerminalModel)
}
