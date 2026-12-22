package line

import (
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
)

func SnapshotRowInto(
	emu emulator.Emulator,
	dst []uv.Cell,
	cols int,
	y int,
) []uv.Cell {
	if cap(dst) < cols {
		dst = make([]uv.Cell, cols)
	}
	dst = dst[:cols]
	for x := range cols {
		dst[x] = CellOrEmpty(emu.CellAt(x, y))
	}
	return dst
}

func CellOrEmpty(
	c *uv.Cell,
) uv.Cell {
	if c == nil {
		return uv.EmptyCell
	}
	return *c
}
