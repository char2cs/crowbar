package model

import (
	"image/color"

	"github.com/charmbracelet/x/vt"
)

const (
	colorSlotForeground = 0
	colorSlotBackground = 1
	colorSlotCursor     = 2
	charsetSlotG0       = 0
	charsetSlotG1       = 1
	charsetASCII        = 'B'
)

type shadowState struct {
	title             string
	iconName          string
	altScreen         bool
	cursorVisible     bool
	cursorShape       vt.CursorStyle
	cursorBlink       bool
	cursorShapeSet    bool
	scrollRegionSet   bool
	scrollTop         int
	scrollBottom      int
	g0                byte
	g1                byte
	glLock            int
	keypadApplication bool
	modes             modeSet
	fg                color.Color
	bg                color.Color
	cursorColor       color.Color
	fgSet             bool
	bgSet             bool
	cursorColorSet    bool
}

func newShadowState() shadowState {
	return shadowState{
		cursorVisible: true,
		g0:            charsetASCII,
		g1:            charsetASCII,
		glLock:        0,
		modes:         make(modeSet),
	}
}

func trackedMode(
	mode int,
) bool {
	switch mode {
	case decModeCursorKeys,
		decModeOrigin,
		decModeAutowrap,
		decModeMouseNormal,
		decModeMouseButton,
		decModeMouseAny,
		decModeFocusEvents,
		decModeMouseSGR,
		decModeMouseURXVT,
		decModeBracketedPaste:
		return true
	}
	return false
}

func (s *shadowState) enableMode(
	mode int,
) {
	if trackedMode(mode) {
		s.modes[mode] = true
	}
}

func (s *shadowState) disableMode(
	mode int,
) {
	if trackedMode(mode) {
		s.modes[mode] = false
	}
}

func (s *shadowState) setCharset(
	slot int,
	designator byte,
) {
	if slot == charsetSlotG0 {
		s.g0 = designator
		return
	}
	s.g1 = designator
}

func (s *shadowState) setDefaultColor(
	slot int,
	c color.Color,
) {
	switch slot {
	case colorSlotForeground:
		s.fg, s.fgSet = c, true
	case colorSlotBackground:
		s.bg, s.bgSet = c, true
	case colorSlotCursor:
		s.cursorColor, s.cursorColorSet = c, true
	}
}

func (s *shadowState) clearDefaultColor(
	slot int,
) {
	switch slot {
	case colorSlotForeground:
		s.fg, s.fgSet = nil, false
	case colorSlotBackground:
		s.bg, s.bgSet = nil, false
	case colorSlotCursor:
		s.cursorColor, s.cursorColorSet = nil, false
	}
}

func (s *shadowState) clearScrollRegion() {
	s.scrollRegionSet = false
	s.scrollTop, s.scrollBottom = 0, 0
}

func (s *shadowState) resetCharsets() {
	s.g0, s.g1, s.glLock = charsetASCII, charsetASCII, 0
}

func (s *shadowState) resetTransientModes() {
	s.altScreen = false
	s.cursorShapeSet = false
	s.cursorShape = vt.CursorBlock
	s.cursorBlink = false
	s.resetCharsets()
	s.clearScrollRegion()
	s.keypadApplication = false
	clear(s.modes)
}
