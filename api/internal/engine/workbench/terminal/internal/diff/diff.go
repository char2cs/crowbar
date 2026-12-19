package diff

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

type Emitter interface {
	Invalidate()

	Prime(
		in screen.Screen,
	)

	Emit(
		in screen.Screen,
	) (
		data []byte,
		needKeyframe bool,
	)
}

func New() Emitter {
	return &differ{}
}
