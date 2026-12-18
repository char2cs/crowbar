package diff

import (
	"image/color"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/shadow"
	"github.com/charmbracelet/x/vt"
)

type chromeBase struct {
	modes           shadow.ModeSet
	title           string
	iconName        string
	cursorVisible   bool
	cursorShapeSet  bool
	cursorShape     vt.CursorStyle
	cursorBlink     bool
	fg, bg          color.Color
	cursorColor     color.Color
	fgSet, bgSet    bool
	cursorColorSet  bool
	scrollRegionSet bool
	scrollTop       int
	scrollBottom    int
	origin          bool
}
