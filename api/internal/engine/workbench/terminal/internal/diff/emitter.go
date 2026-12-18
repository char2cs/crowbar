package diff

import (
	"bytes"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/line"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/sequence"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/shadow"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

const (
	rotationScanLimit = 256
	gridCellBytes     = 32
)

type DiffEmitter struct {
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

func NewDiffEmitter() *DiffEmitter {
	return &DiffEmitter{}
}

func (e *DiffEmitter) Invalidate() {
	e.valid = false
}

func (e *DiffEmitter) Prime(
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

func (e *DiffEmitter) Emit(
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

func (e *DiffEmitter) mustKeyframe(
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

func (e *DiffEmitter) geometryChanged(
	emu emulator.Emulator,
) bool {
	resized := emu.Width() != e.cols || emu.Height() != e.rows
	switched := emu.IsAltScreen() != e.alt
	shrunk := emu.ScrollbackLen() < e.scrollbackLen
	return resized || switched || shrunk
}

func (e *DiffEmitter) chromeDrifted(
	sh *shadow.State,
) bool {
	regionMoved := sh.ScrollRegionSet != e.chrome.scrollRegionSet || sh.ScrollTop != e.chrome.scrollTop
	bottomMoved := sh.ScrollBottom != e.chrome.scrollBottom || sh.Modes[shadow.DecModeOrigin] != e.chrome.origin
	return regionMoved || bottomMoved
}

func scrollsInsideRegion(
	sh *shadow.State,
) bool {
	return sh.ScrollRegionSet || sh.Modes[shadow.DecModeOrigin]
}

func (e *DiffEmitter) forgetGridContent() {
	for y := range e.lastGrid {
		e.lastGrid[y] = e.lastGrid[y][:0]
	}
}

func (e *DiffEmitter) writeDelta(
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

func (e *DiffEmitter) commit(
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

func (e *DiffEmitter) scrollbackNewStart(
	vm view,
	sbLen int,
) (
	start int,
	ok bool,
) {
	if e.alt {
		return sbLen, true
	}
	if e.scrollbackLen == 0 {
		return 0, true
	}
	if sbLen < vm.scrollbackLines {
		return e.scrollbackLen, true
	}
	return e.rotatedStart(vm.emu, sbLen)
}

func (e *DiffEmitter) rotatedStart(
	emu emulator.Emulator,
	sbLen int,
) (
	start int,
	ok bool,
) {
	lowest := max(sbLen-1-rotationScanLimit, 0)
	for i := sbLen - 1; i >= lowest; i-- {
		if scrollbackLineHash(emu, i) == e.scrollbackTail {
			return i + 1, true
		}
	}
	return 0, false
}

func EmitterGridBytes(
	cols int,
	rows int,
) int64 {
	return int64(cols) * int64(rows) * gridCellBytes
}

func (e *DiffEmitter) writeScrollbackDelta(
	b *bytes.Buffer,
	emu emulator.Emulator,
	start int,
	cols int,
	rows int,
) {
	sbLen := emu.ScrollbackLen()
	if e.alt || start >= sbLen {
		return
	}
	wrapOff := e.clientAutowrapOff()
	if wrapOff {
		b.WriteString(ansi.SetModeAutoWrap)
	}
	top := emu.RowWrapped(0)
	b.WriteString(cup(1, 1))
	for i := start; i < sbLen; i++ {
		e.writeScrollbackRow(b, emu, i, start, cols)
	}
	k := min(sbLen-start, rows)
	if top {
		row := snapshotRowInto(emu, e.lastGrid[0], cols, 0)
		b.Write(line.AppendChainRow(b.AvailableBuffer(), row, cols, true, line.NextBreaks, ""))
		e.lastGrid[0] = row[:0]
		k = min(sbLen-start, rows-1)
	}
	b.WriteString(cup(rows, 1))
	for range k {
		b.WriteString(sequence.LineBreak)
	}
	if wrapOff {
		b.WriteString(ansi.ResetModeAutoWrap)
	}
	e.lastWrapped[0] = top
}

func (e *DiffEmitter) writeScrollbackRow(
	b *bytes.Buffer,
	emu emulator.Emulator,
	i int,
	start int,
	cols int,
) {
	wrapped := emu.ScrollbackRowWrapped(i) && (i > start || e.lastWrapped[0])
	if !wrapped && i > start {
		b.WriteString(sequence.LineBreak)
	}
	if !wrapped {
		b.WriteString(ansi.EraseLineRight)
	}
	next := line.RowChainNext(emu, 0)
	if i+1 < emu.ScrollbackLen() {
		next = line.ScrollbackChainNext(emu, i+1)
	}
	b.Write(line.AppendChainRow(b.AvailableBuffer(), emu.ScrollbackLine(i), cols, line.RowWrap(wrapped), next, ""))
}

func (e *DiffEmitter) writeScreenDiff(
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

func (e *DiffEmitter) flowStart(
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

func (e *DiffEmitter) writeChain(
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
		e.lastGrid[y] = snapshotRowInto(emu, e.lastGrid[y], cols, y)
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

func (e *DiffEmitter) clientAutowrapOff() bool {
	on, ok := e.chrome.modes[shadow.DecModeAutowrap]
	return ok && !on
}

func (e *DiffEmitter) regionEndsInside(
	y0 int,
	end int,
) bool {
	bottom := e.chrome.scrollBottom - 1
	return e.chrome.scrollRegionSet && y0 <= bottom && bottom < end
}
