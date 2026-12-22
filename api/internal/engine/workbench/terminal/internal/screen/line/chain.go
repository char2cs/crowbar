package line

import (
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
)

func RowChainNext(
	emu emulator.Emulator,
	y int,
) ChainNext {
	if !emu.RowWrapped(y) {
		return NextBreaks
	}
	return wrapNext(emu.CellAt(0, y))
}

func ScrollbackChainNext(
	emu emulator.Emulator,
	i int,
) ChainNext {
	if !emu.ScrollbackRowWrapped(i) {
		return NextBreaks
	}
	return wrapNext(emu.ScrollbackLine(i).At(0))
}

func wrapNext(
	first *uv.Cell,
) ChainNext {
	if first != nil && first.Width > 1 {
		return NextWrapsWide
	}
	return NextWraps
}

func AppendChainRow(
	dst []byte,
	cells []uv.Cell,
	cols int,
	wrapped RowWrap,
	next ChainNext,
	brk string,
) []byte {
	if next != NextBreaks {
		return appendJoinedRow(dst, cells, cols, next)
	}
	dst, end := appendTrimmedLine(dst, cells, len(cells))
	if wrapped && end == 0 {
		dst, end = append(dst, ' '), 1
	}
	if wrapped && end < cols {
		dst = append(dst, ansi.EraseLineRight...)
	}
	return append(dst, brk...)
}

func appendJoinedRow(
	dst []byte,
	cells []uv.Cell,
	cols int,
	next ChainNext,
) []byte {
	head := PadToCols(cells, cols)
	n := len(head)
	fillsRow := next == NextWrapsWide && n == cols
	if fillsRow && noGlyph(&head[n-1]) {
		n--
	}
	dst, _ = appendLine(dst, head, n)
	return dst
}

func noGlyph(
	c *uv.Cell,
) bool {
	return c.Width == 1 && (c.Content == "" || c.Content == " ")
}

func PadToCols(
	cells []uv.Cell,
	cols int,
) (out []uv.Cell) {
	if len(cells) >= cols {
		return cells
	}
	out = make([]uv.Cell, cols)
	for i := copy(out, cells); i < cols; i++ {
		out[i] = uv.EmptyCell
	}
	return out
}

func ChainEnd(
	emu emulator.Emulator,
	y int,
	rows int,
) int {
	for y+1 < rows && emu.RowWrapped(y+1) {
		y++
	}
	return y
}
