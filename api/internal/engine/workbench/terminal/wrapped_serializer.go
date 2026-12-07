package terminal

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

type wrappedSerializer struct {
	inner model.Serializer
}

func (w wrappedSerializer) Serialize(
	screen session.Screen,
) []byte {
	wrapped, ok := screen.Input.(*wrappedModel)
	if !ok {
		return nil
	}
	return w.inner.Serialize(wrapped.TerminalModel)
}
