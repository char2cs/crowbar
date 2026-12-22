package diff

import (
	"strconv"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/line"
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
		grid[y] = line.SnapshotRowInto(emu, nil, cols, y)
	}
	return grid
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
		live := line.CellOrEmpty(emu.CellAt(x, y))
		if !live.Equal(&lastRow[x]) {
			return false
		}
	}
	return true
}
