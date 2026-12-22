package emulator

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator/grid"
)

type Emulator struct {
	grid.Cells
	grid.Wrap
	grid.Scrollback
	grid.Cursor
	IO
	Setter
}

func Of[E interface {
	grid.Cells
	grid.Wrap
	grid.Scrollback
	grid.Cursor
	IO
	Setter
}](
	impl E,
) Emulator {
	return Emulator{
		Cells:      impl,
		Wrap:       impl,
		Scrollback: impl,
		Cursor:     impl,
		IO:         impl,
		Setter:     impl,
	}
}
