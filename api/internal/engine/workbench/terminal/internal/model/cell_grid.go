package model

import uv "github.com/charmbracelet/ultraviolet"

type cellGrid interface {
	Width() int
	Height() int
	CellAt(
		x int,
		y int,
	) *uv.Cell
}
