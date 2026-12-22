package diff

import (
	"bytes"

	"github.com/charmbracelet/x/ansi"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/line"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/sequence"
)

const rotationScanLimit = 256

const (
	fnvOffset64 = 14695981039346656037
	fnvPrime64  = 1099511628211
)

func (e *differ) scrollbackNewStart(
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

func (e *differ) rotatedStart(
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

func (e *differ) writeScrollbackDelta(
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
		row := line.SnapshotRowInto(emu, e.lastGrid[0], cols, 0)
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

func (e *differ) writeScrollbackRow(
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
