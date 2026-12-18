package grid

import uv "github.com/charmbracelet/ultraviolet"

type Scrollback interface {
	ScrollbackLen() int
	ScrollbackLine(
		y int,
	) uv.Line
}
