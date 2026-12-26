package grid

import uv "github.com/charmbracelet/ultraviolet"

type Cells interface {
	Width() int
	Height() int
	CellAt(
		x int,
		y int,
	) *uv.Cell
}
