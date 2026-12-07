package model

import uv "github.com/charmbracelet/ultraviolet"

type cursorReader interface {
	CursorPosition() uv.Position
	IsAltScreen() bool
}
