package renderer

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/diff"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

type Renderer interface {
	NewScreen(
		cols int,
		rows int,
		scrollbackLines int,
	) (
		screen.Screen,
		serialize.Encoder,
	)

	NewEmitter() diff.Emitter

	GridBytes(
		cols int,
		rows int,
	) int64
}

func New() Renderer {
	return vt{encoder: serialize.Func(serialize.VT)}
}
