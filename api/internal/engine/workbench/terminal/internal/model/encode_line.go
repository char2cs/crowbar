package model

import (
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

func encodeTrimmedLine(
	cells []uv.Cell,
	width int,
) string {
	line, _ := appendTrimmedLine(nil, cells, width)
	return string(line)
}

func appendLine(
	dst []byte,
	cells []uv.Cell,
	width int,
) (
	out []byte,
	end int,
) {
	return appendCells(dst, cells, min(width, len(cells)))
}

func appendTrimmedLine(
	dst []byte,
	cells []uv.Cell,
	width int,
) (
	out []byte,
	end int,
) {
	return appendCells(dst, cells, trimmedEnd(cells, min(width, len(cells))))
}

func trimmedEnd(
	cells []uv.Cell,
	width int,
) (last int) {
	for i := range width {
		if !cellBlank(&cells[i]) {
			last = i + 1
		}
	}
	return last
}

func appendCells(
	dst []byte,
	cells []uv.Cell,
	last int,
) (
	out []byte,
	end int,
) {
	out = dst
	var cur uv.Style
	for end < last {
		c := &cells[end]
		out = append(out, uv.StyleDiff(&cur, &c.Style)...)
		cur = c.Style
		out = appendCellContent(out, c)
		end += max(c.Width, 1)
	}
	if !cur.IsZero() {
		out = append(out, ansi.ResetStyle...)
	}
	return out, end
}

func appendCellContent(
	dst []byte,
	c *uv.Cell,
) []byte {
	if c.Content == "" {
		return append(dst, ' ')
	}
	return append(dst, c.Content...)
}

func cellBlank(
	c *uv.Cell,
) bool {
	if !c.Style.IsZero() {
		return false
	}
	if !c.Link.IsZero() {
		return false
	}
	return c.Content == "" || c.Content == " "
}
