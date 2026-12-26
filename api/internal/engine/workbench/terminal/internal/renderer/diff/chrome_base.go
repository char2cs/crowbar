package diff

import (
	"bytes"
	"image/color"
	"maps"
	"slices"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/sequence"
)

func captureChrome(
	sh *decmode.State,
) chromeBase {
	return captureChromeModes(sh, maps.Clone(sh.Modes))
}

func captureChromeModes(
	sh *decmode.State,
	modes decmode.ModeSet,
) chromeBase {
	return chromeBase{
		modes:           modes,
		title:           sh.Title,
		iconName:        sh.IconName,
		cursorVisible:   sh.CursorVisible,
		cursorShapeSet:  sh.CursorShapeSet,
		cursorShape:     sh.CursorShape,
		cursorBlink:     sh.CursorBlink,
		fg:              sh.Fg,
		bg:              sh.Bg,
		cursorColor:     sh.CursorColor,
		fgSet:           sh.FgSet,
		bgSet:           sh.BgSet,
		cursorColorSet:  sh.CursorColorSet,
		scrollRegionSet: sh.ScrollRegionSet,
		scrollTop:       sh.ScrollTop,
		scrollBottom:    sh.ScrollBottom,
		origin:          sh.Modes[decmode.DecModeOrigin],
	}
}

func (e *differ) recaptureChrome(
	sh *decmode.State,
) chromeBase {
	modes := e.chrome.modes
	if !maps.Equal(sh.Modes, modes) {
		modes = maps.Clone(sh.Modes)
	}
	return captureChromeModes(sh, modes)
}

func colorsEqual(
	a color.Color,
	b color.Color,
) bool {
	if a == nil || b == nil {
		return a == b
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

func (e *differ) writeChromeDelta(
	b *bytes.Buffer,
	sh *decmode.State,
) {
	e.writeModeDelta(b, sh)
	if sh.Title != e.chrome.title {
		b.WriteString(sequence.OSCTitle(sequence.OSCCodeTitle, sequence.SanitizeOSCText(sh.Title)))
	}
	if sh.IconName != e.chrome.iconName {
		b.WriteString(sequence.OSCTitle(sequence.OSCCodeIcon, sequence.SanitizeOSCText(sh.IconName)))
	}
	e.writeCursorChromeDelta(b, sh)
}

func (e *differ) writeModeDelta(
	b *bytes.Buffer,
	sh *decmode.State,
) {
	if maps.Equal(sh.Modes, e.chrome.modes) {
		return
	}
	for _, mode := range modeEmitOrder(sh.Modes, e.chrome.modes) {
		if !e.modeChanged(sh, mode) {
			continue
		}
		if sh.Modes[mode] {
			b.WriteString(ansi.SetMode(ansi.DECMode(mode)))
			continue
		}
		b.WriteString(ansi.ResetMode(ansi.DECMode(mode)))
	}
}

func modeEmitOrder(
	now decmode.ModeSet,
	was decmode.ModeSet,
) []int {
	known := sequence.SerializedModeOrder()
	union := make(decmode.ModeSet, len(now)+len(was))
	maps.Copy(union, now)
	maps.Copy(union, was)
	extra := slices.DeleteFunc(slices.Sorted(maps.Keys(union)), func(mode int) bool {
		return mode == decmode.DecModeOrigin || slices.Contains(known, mode)
	})
	return append(known, extra...)
}

func (e *differ) modeChanged(
	sh *decmode.State,
	mode int,
) bool {
	now, nowSet := sh.Modes[mode]
	was, wasSet := e.chrome.modes[mode]
	return nowSet != wasSet || now != was
}

func (e *differ) writeCursorChromeDelta(
	b *bytes.Buffer,
	sh *decmode.State,
) {
	e.writeCursorVisibilityDelta(b, sh)
	e.writeCursorShapeDelta(b, sh)
	e.writeForegroundDelta(b, sh)
	e.writeBackgroundDelta(b, sh)
	e.writeCursorColorDelta(b, sh)
}

func (e *differ) writeCursorVisibilityDelta(
	b *bytes.Buffer,
	sh *decmode.State,
) {
	if sh.CursorVisible == e.chrome.cursorVisible {
		return
	}
	if sh.CursorVisible {
		b.WriteString(ansi.SetMode(ansi.DECMode(decmode.DecModeCursorVisible)))
		return
	}
	b.WriteString(ansi.ResetMode(ansi.DECMode(decmode.DecModeCursorVisible)))
}

func (e *differ) writeCursorShapeDelta(
	b *bytes.Buffer,
	sh *decmode.State,
) {
	c := &e.chrome
	styleChanged := sh.CursorShape != c.cursorShape || sh.CursorBlink != c.cursorBlink
	changed := !c.cursorShapeSet || styleChanged
	switch {
	case sh.CursorShapeSet && changed:
		b.WriteString(ansi.SetCursorStyle(sequence.CursorStyleCode(sh)))
	case !sh.CursorShapeSet && c.cursorShapeSet:
		b.WriteString(ansi.SetCursorStyle(sequence.CursorStyleDefault))
	}
}

func (e *differ) writeForegroundDelta(
	b *bytes.Buffer,
	sh *decmode.State,
) {
	c := &e.chrome
	changed := !c.fgSet || !colorsEqual(sh.Fg, c.fg)
	switch {
	case sh.FgSet && changed:
		b.WriteString(sequence.OSCColor(sequence.OSCCodeForeground, sh.Fg))
	case !sh.FgSet && c.fgSet:
		b.WriteString(ansi.ResetForegroundColor)
	}
}

func (e *differ) writeBackgroundDelta(
	b *bytes.Buffer,
	sh *decmode.State,
) {
	c := &e.chrome
	changed := !c.bgSet || !colorsEqual(sh.Bg, c.bg)
	switch {
	case sh.BgSet && changed:
		b.WriteString(sequence.OSCColor(sequence.OSCCodeBackground, sh.Bg))
	case !sh.BgSet && c.bgSet:
		b.WriteString(ansi.ResetBackgroundColor)
	}
}

func (e *differ) writeCursorColorDelta(
	b *bytes.Buffer,
	sh *decmode.State,
) {
	c := &e.chrome
	changed := !c.cursorColorSet || !colorsEqual(sh.CursorColor, c.cursorColor)
	switch {
	case sh.CursorColorSet && changed:
		b.WriteString(sequence.OSCColor(sequence.OSCCodeCursorColor, sh.CursorColor))
	case !sh.CursorColorSet && c.cursorColorSet:
		b.WriteString(ansi.ResetCursorColor)
	}
}

type chromeBase struct {
	modes           decmode.ModeSet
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
