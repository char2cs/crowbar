package renderer

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/diff"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/render"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/serialize"
)

type vt struct{}

func New() render.Renderer {
	return vt{}
}

func (vt) NewScreen(
	cols int,
	rows int,
	scrollbackLines int,
) (
	screen.Screen,
	render.Serializer,
) {
	return model.New(cols, rows, scrollbackLines), serialize.Func(serialize.VT)
}

func (vt) NewEmitter() render.Emitter {
	return diff.New()
}

func (vt) GridBytes(
	cols int,
	rows int,
) int64 {
	return diff.GridBytes(cols, rows)
}
