package grid

import uv "github.com/charmbracelet/ultraviolet"

type Cursor interface {
	CursorPosition() uv.Position
	IsAltScreen() bool
}
