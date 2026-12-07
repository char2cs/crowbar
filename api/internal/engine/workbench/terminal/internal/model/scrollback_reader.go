package model

import uv "github.com/charmbracelet/ultraviolet"

type scrollbackReader interface {
	ScrollbackLen() int
	ScrollbackLine(
		y int,
	) uv.Line
}
