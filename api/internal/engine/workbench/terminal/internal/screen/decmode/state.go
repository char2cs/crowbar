package decmode

import (
	"image/color"

	"github.com/charmbracelet/x/vt"
)

const (
	ColorSlotForeground = 0
	ColorSlotBackground = 1
	ColorSlotCursor     = 2
	CharsetSlotG0       = 0
	CharsetSlotG1       = 1
	CharsetASCII        = 'B'
)

type State struct {
	Title             string
	IconName          string
	AltScreen         bool
	CursorVisible     bool
	CursorShape       vt.CursorStyle
	CursorBlink       bool
	CursorShapeSet    bool
	ScrollRegionSet   bool
	ScrollTop         int
	ScrollBottom      int
	G0                byte
	G1                byte
	GlLock            int
	KeypadApplication bool
	Synchronized      bool
	Modes             ModeSet
	Fg                color.Color
	Bg                color.Color
	CursorColor       color.Color
	FgSet             bool
	BgSet             bool
	CursorColorSet    bool
}

func New() State {
	return State{
		CursorVisible: true,
		G0:            CharsetASCII,
		G1:            CharsetASCII,
		GlLock:        0,
		Modes:         make(ModeSet),
	}
}

func trackedMode(
	mode int,
) bool {
	switch mode {
	case DecModeCursorKeys,
		DecModeOrigin,
		DecModeAutowrap,
		DecModeMouseNormal,
		DecModeMouseButton,
		DecModeMouseAny,
		DecModeFocusEvents,
		DecModeMouseSGR,
		DecModeMouseURXVT,
		DecModeBracketedPaste:
		return true
	}
	return false
}

func (s *State) EnableMode(
	mode int,
) {
	if trackedMode(mode) {
		s.Modes[mode] = true
	}
}

func (s *State) DisableMode(
	mode int,
) {
	if trackedMode(mode) {
		s.Modes[mode] = false
	}
}

func (s *State) SetCharset(
	slot int,
	designator byte,
) {
	if slot == CharsetSlotG0 {
		s.G0 = designator
		return
	}
	s.G1 = designator
}

func (s *State) SetDefaultColor(
	slot int,
	c color.Color,
) {
	switch slot {
	case ColorSlotForeground:
		s.Fg, s.FgSet = c, true
	case ColorSlotBackground:
		s.Bg, s.BgSet = c, true
	case ColorSlotCursor:
		s.CursorColor, s.CursorColorSet = c, true
	}
}

func (s *State) ClearDefaultColor(
	slot int,
) {
	switch slot {
	case ColorSlotForeground:
		s.Fg, s.FgSet = nil, false
	case ColorSlotBackground:
		s.Bg, s.BgSet = nil, false
	case ColorSlotCursor:
		s.CursorColor, s.CursorColorSet = nil, false
	}
}

func (s *State) ClearScrollRegion() {
	s.ScrollRegionSet = false
	s.ScrollTop, s.ScrollBottom = 0, 0
}

func (s *State) ResetCharsets() {
	s.G0, s.G1, s.GlLock = CharsetASCII, CharsetASCII, 0
}

func (s *State) ResetTransientModes() {
	s.AltScreen = false
	s.CursorShapeSet = false
	s.CursorShape = vt.CursorBlock
	s.CursorBlink = false
	s.ResetCharsets()
	s.ClearScrollRegion()
	s.KeypadApplication = false
	s.Synchronized = false
	clear(s.Modes)
}
