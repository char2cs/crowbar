package sequence

import (
	"github.com/charmbracelet/x/vt"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
)

const (
	CursorStyleDefault   = 0
	cursorStyleBlock     = 1
	cursorStyleUnderline = 3
	cursorStyleBar       = 5
)

func CursorStyleCode(
	sh *decmode.State,
) int {
	base := cursorStyleBase(sh.CursorShape)
	if !sh.CursorBlink {
		return base + 1
	}
	return base
}

func cursorStyleBase(
	shape vt.CursorStyle,
) int {
	switch shape {
	case vt.CursorUnderline:
		return cursorStyleUnderline
	case vt.CursorBar:
		return cursorStyleBar
	case vt.CursorBlock:
		return cursorStyleBlock
	}
	return cursorStyleBlock
}
