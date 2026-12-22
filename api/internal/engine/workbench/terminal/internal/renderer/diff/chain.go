package diff

import (
	"bytes"
	"strconv"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/line"
)

func scrollsInsideRegion(
	sh *decmode.State,
) bool {
	return sh.ScrollRegionSet || sh.Modes[decmode.DecModeOrigin]
}

func (e *differ) writeScreenDiff(
	b *bytes.Buffer,
	emu emulator.Emulator,
	cols int,
	rows int,
) (dirty bool) {
	for y, end := 0, 0; y < rows; y = end + 1 {
		end = line.ChainEnd(emu, y, rows)
		from := e.flowStart(emu, y, end, cols)
		if from > end {
			continue
		}
		dirty = true
		e.writeChain(b, emu, from, end, cols)
	}
	return dirty
}

func (e *differ) flowStart(
	emu emulator.Emulator,
	y0 int,
	end int,
	cols int,
) int {
	for y := y0; y <= end; y++ {
		if emu.RowWrapped(y) != e.lastWrapped[y] {
			return y0
		}
		if !rowEqualsGrid(emu, e.lastGrid[y], cols, y) {
			return y
		}
	}
	return end + 1
}

func (e *differ) writeChain(
	b *bytes.Buffer,
	emu emulator.Emulator,
	y0 int,
	end int,
	cols int,
) {
	continuation := emu.RowWrapped(y0)
	wrapOff := end > y0 && e.clientAutowrapOff()
	if wrapOff {
		b.WriteString(ansi.SetModeAutoWrap)
	}
	lift := e.regionEndsInside(y0, end)
	if lift {
		b.WriteString(ansi.SetTopBottomMargins(0, 0))
	}
	b.Grow((end - y0 + 1) * cols)
	b.WriteString(cup(y0+1, 1))
	if !continuation {
		b.WriteString(ansi.EraseLineRight)
	}
	for y := y0; y <= end; y++ {
		e.lastGrid[y] = line.SnapshotRowInto(emu, e.lastGrid[y], cols, y)
		wrapped := line.RowWrap(emu.RowWrapped(y))
		b.Write(line.AppendChainRow(b.AvailableBuffer(), e.lastGrid[y], cols, wrapped, line.RowChainNext(emu, y+1), ""))
		e.lastWrapped[y] = emu.RowWrapped(y) && (y > y0 || e.lastWrapped[y])
	}
	if lift {
		b.WriteString(ansi.SetTopBottomMargins(e.chrome.scrollTop, e.chrome.scrollBottom))
	}
	if wrapOff {
		b.WriteString(ansi.ResetModeAutoWrap)
	}
}

func writeCursorPosition(
	b *bytes.Buffer,
	emu emulator.Emulator,
) {
	cur := emu.CursorPosition()
	b.WriteString(cup(cur.Y+1, cur.X+1))
}

func (e *differ) clientAutowrapOff() bool {
	on, ok := e.chrome.modes[decmode.DecModeAutowrap]
	return ok && !on
}

func (e *differ) regionEndsInside(
	y0 int,
	end int,
) bool {
	bottom := e.chrome.scrollBottom - 1
	return e.chrome.scrollRegionSet && y0 <= bottom && bottom < end
}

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
