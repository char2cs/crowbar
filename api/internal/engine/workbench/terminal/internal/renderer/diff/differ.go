package diff

import (
	"bytes"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/line"
)

const gridCellBytes = 32

type differ struct {
	valid bool

	cols, rows     int
	alt            bool
	scrollbackLen  int
	scrollbackTail uint64
	lastGrid       [][]uv.Cell
	lastWrapped    []bool
	lastCursor     uv.Position
	chrome         chromeBase
}

func (e *differ) Invalidate() {
	e.valid = false
}

func (e *differ) Prime(
	m screen.Screen,
) {
	vm, ok := viewOf(m)
	if !ok {
		return
	}
	emu := vm.emu
	e.cols, e.rows = emu.Width(), emu.Height()
	e.alt = emu.IsAltScreen()
	e.scrollbackLen = emu.ScrollbackLen()
	e.scrollbackTail = 0
	if e.scrollbackLen > 0 {
		e.scrollbackTail = scrollbackLineHash(emu, e.scrollbackLen-1)
	}
	e.lastCursor = emu.CursorPosition()
	e.lastGrid = snapshotGrid(emu, e.cols, e.rows)
	e.lastWrapped = make([]bool, e.rows)
	for y := range e.lastWrapped {
		e.lastWrapped[y] = emu.RowWrapped(y)
	}
	e.chrome = captureChrome(vm.shadow)
	e.valid = true
}

func (e *differ) Emit(
	m screen.Screen,
) (
	data []byte,
	needKeyframe bool,
) {
	vm, ok := viewOf(m)
	if !ok || e.mustKeyframe(vm) {
		return nil, true
	}
	sbLen := vm.emu.ScrollbackLen()
	sbStart, found := e.scrollbackNewStart(vm, sbLen)
	if !found {
		return nil, true
	}
	newLines := sbLen - sbStart
	if newLines > 0 && !e.alt {
		if scrollsInsideRegion(vm.shadow) {
			return nil, true
		}
		e.forgetGridContent()
	}
	var b bytes.Buffer
	e.writeDelta(&b, vm, sbStart)
	e.commit(vm, newLines)
	if b.Len() == 0 {
		return nil, false
	}
	return b.Bytes(), false
}

func (e *differ) mustKeyframe(
	vm view,
) bool {
	if !e.valid {
		return true
	}
	if e.geometryChanged(vm.emu) {
		return true
	}
	return e.chromeDrifted(vm.shadow)
}

func (e *differ) geometryChanged(
	emu emulator.Emulator,
) bool {
	resized := emu.Width() != e.cols || emu.Height() != e.rows
	switched := emu.IsAltScreen() != e.alt
	shrunk := emu.ScrollbackLen() < e.scrollbackLen
	return resized || switched || shrunk
}

func (e *differ) chromeDrifted(
	sh *decmode.State,
) bool {
	regionMoved := sh.ScrollRegionSet != e.chrome.scrollRegionSet || sh.ScrollTop != e.chrome.scrollTop
	bottomMoved := sh.ScrollBottom != e.chrome.scrollBottom || sh.Modes[decmode.DecModeOrigin] != e.chrome.origin
	return regionMoved || bottomMoved
}

func (e *differ) forgetGridContent() {
	for y := range e.lastGrid {
		e.lastGrid[y] = e.lastGrid[y][:0]
	}
}

func (e *differ) writeDelta(
	b *bytes.Buffer,
	vm view,
	sbStart int,
) {
	emu := vm.emu
	cols, rows := emu.Width(), emu.Height()
	e.writeScrollbackDelta(b, emu, sbStart, cols, rows)
	dirty := e.writeScreenDiff(b, emu, cols, rows)
	if dirty || emu.CursorPosition() != e.lastCursor {
		writeCursorPosition(b, emu)
	}
	e.writeChromeDelta(b, vm.shadow)
}

func (e *differ) commit(
	vm view,
	newLines int,
) {
	sbLen := vm.emu.ScrollbackLen()
	e.scrollbackLen = sbLen
	if newLines > 0 && sbLen > 0 {
		e.scrollbackTail = scrollbackLineHash(vm.emu, sbLen-1)
	}
	e.lastCursor = vm.emu.CursorPosition()
	e.chrome = e.recaptureChrome(vm.shadow)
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

func GridBytes(
	cols int,
	rows int,
) int64 {
	return int64(cols) * int64(rows) * gridCellBytes
}
