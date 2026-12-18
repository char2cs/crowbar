package render

import "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"

type Renderer interface {
	NewScreen(
		cols int,
		rows int,
		scrollbackLines int,
	) (
		screen.Screen,
		Serializer,
	)

	NewEmitter() Emitter

	GridBytes(
		cols int,
		rows int,
	) int64
}
