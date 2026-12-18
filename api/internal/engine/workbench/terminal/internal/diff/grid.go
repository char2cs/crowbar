package diff

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/line"
	uv "github.com/charmbracelet/ultraviolet"
)

const (
	fnvOffset64 = 14695981039346656037
	fnvPrime64  = 1099511628211
)

func cup(
	row int,
	col int,
) string {
	return "\x1b[" + strconv.Itoa(row) + ";" + strconv.Itoa(col) + "H"
}

func scrollbackLineHash(
	emu emulator.Emulator,
	idx int,
) uint64 {
	cells := emu.ScrollbackLine(idx)
	return fnv64a([]byte(line.EncodeTrimmed(cells, len(cells))))
}

func fnv64a(
	data []byte,
) uint64 {
	hash := uint64(fnvOffset64)
	for _, b := range data {
		hash ^= uint64(b)
		hash *= fnvPrime64
	}
	return hash
}

func snapshotGrid(
	emu emulator.Emulator,
	cols int,
	rows int,
) (grid [][]uv.Cell) {
	grid = make([][]uv.Cell, rows)
	for y := range rows {
		grid[y] = snapshotRowInto(emu, nil, cols, y)
	}
	return grid
}

func snapshotRowInto(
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
		dst[x] = cellOrEmpty(emu.CellAt(x, y))
	}
	return dst
}

func cellOrEmpty(
	c *uv.Cell,
) uv.Cell {
	if c == nil {
		return uv.EmptyCell
	}
	return *c
}

func rowEqualsGrid(
	emu emulator.Emulator,
	lastRow []uv.Cell,
	cols int,
	y int,
) bool {
	if lastRow == nil || len(lastRow) != cols {
		return false
	}
	for x := range cols {
		live := cellOrEmpty(emu.CellAt(x, y))
		if !live.Equal(&lastRow[x]) {
			return false
		}
	}
	return true
}
