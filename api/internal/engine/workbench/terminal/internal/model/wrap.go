package model

import (
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

func rowChainNext(
	emu emulator,
	y int,
) chainNext {
	if !emu.RowWrapped(y) {
		return nextBreaks
	}
	return wrapNext(emu.CellAt(0, y))
}

func scrollbackChainNext(
	emu emulator,
	i int,
) chainNext {
	if !emu.ScrollbackRowWrapped(i) {
		return nextBreaks
	}
	return wrapNext(emu.ScrollbackLine(i).At(0))
}

func wrapNext(
	first *uv.Cell,
) chainNext {
	if first != nil && first.Width > 1 {
		return nextWrapsWide
	}
	return nextWraps
}

func appendChainRow(
	dst []byte,
	cells []uv.Cell,
	cols int,
	wrapped rowWrap,
	next chainNext,
	brk string,
) []byte {
	if next != nextBreaks {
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
	next chainNext,
) []byte {
	head := padToCols(cells, cols)
	n := len(head)
	fillsRow := next == nextWrapsWide && n == cols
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

func padToCols(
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

func chainEnd(
	emu emulator,
	y int,
	rows int,
) int {
	for y+1 < rows && emu.RowWrapped(y+1) {
		y++
	}
	return y
}
