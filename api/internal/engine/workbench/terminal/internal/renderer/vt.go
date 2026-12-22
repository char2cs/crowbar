package renderer

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/diff"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/vtscreen"
)

type vt struct {
	encoder serialize.Encoder
}

func (v vt) NewScreen(
	cols int,
	rows int,
	scrollbackLines int,
) (
	screen.Screen,
	serialize.Encoder,
) {
	return vtscreen.New(cols, rows, scrollbackLines), v.encoder
}

func (vt) NewEmitter() diff.Emitter {
	return diff.New()
}

func (vt) GridBytes(
	cols int,
	rows int,
) int64 {
	return diff.GridBytes(cols, rows)
}
