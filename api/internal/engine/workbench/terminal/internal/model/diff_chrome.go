package model

import (
	"bytes"
	"image/color"
	"maps"
	"slices"

	"github.com/charmbracelet/x/ansi"
)

func captureChrome(
	sh *shadowState,
) chromeBase {
	return captureChromeModes(sh, maps.Clone(sh.modes))
}

func captureChromeModes(
	sh *shadowState,
	modes modeSet,
) chromeBase {
	return chromeBase{
		modes:           modes,
		title:           sh.title,
		iconName:        sh.iconName,
		cursorVisible:   sh.cursorVisible,
		cursorShapeSet:  sh.cursorShapeSet,
		cursorShape:     sh.cursorShape,
		cursorBlink:     sh.cursorBlink,
		fg:              sh.fg,
		bg:              sh.bg,
		cursorColor:     sh.cursorColor,
		fgSet:           sh.fgSet,
		bgSet:           sh.bgSet,
		cursorColorSet:  sh.cursorColorSet,
		scrollRegionSet: sh.scrollRegionSet,
		scrollTop:       sh.scrollTop,
		scrollBottom:    sh.scrollBottom,
		origin:          sh.modes[decModeOrigin],
	}
}

func (e *DiffEmitter) recaptureChrome(
	sh *shadowState,
) chromeBase {
	modes := e.chrome.modes
	if !maps.Equal(sh.modes, modes) {
		modes = maps.Clone(sh.modes)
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

func (e *DiffEmitter) writeChromeDelta(
	b *bytes.Buffer,
	sh *shadowState,
) {
	e.writeModeDelta(b, sh)
	if sh.title != e.chrome.title {
		b.WriteString(oscTitleSeq(oscCodeTitle, sanitizeOSCText(sh.title)))
	}
	if sh.iconName != e.chrome.iconName {
		b.WriteString(oscTitleSeq(oscCodeIcon, sanitizeOSCText(sh.iconName)))
	}
	e.writeCursorChromeDelta(b, sh)
}

func (e *DiffEmitter) writeModeDelta(
	b *bytes.Buffer,
	sh *shadowState,
) {
	if maps.Equal(sh.modes, e.chrome.modes) {
		return
	}
	for _, mode := range modeEmitOrder(sh.modes, e.chrome.modes) {
		if !e.modeChanged(sh, mode) {
			continue
		}
		if sh.modes[mode] {
			b.WriteString(ansi.SetMode(ansi.DECMode(mode)))
			continue
		}
		b.WriteString(ansi.ResetMode(ansi.DECMode(mode)))
	}
}

func modeEmitOrder(
	now modeSet,
	was modeSet,
) []int {
	known := serializedModeOrder()
	union := make(modeSet, len(now)+len(was))
	maps.Copy(union, now)
	maps.Copy(union, was)
	extra := slices.DeleteFunc(slices.Sorted(maps.Keys(union)), func(mode int) bool {
		return mode == decModeOrigin || slices.Contains(known, mode)
	})
	return append(known, extra...)
}

func (e *DiffEmitter) modeChanged(
	sh *shadowState,
	mode int,
) bool {
	now, nowSet := sh.modes[mode]
	was, wasSet := e.chrome.modes[mode]
	return nowSet != wasSet || now != was
}

func (e *DiffEmitter) writeCursorChromeDelta(
	b *bytes.Buffer,
	sh *shadowState,
) {
	e.writeCursorVisibilityDelta(b, sh)
	e.writeCursorShapeDelta(b, sh)
	e.writeForegroundDelta(b, sh)
	e.writeBackgroundDelta(b, sh)
	e.writeCursorColorDelta(b, sh)
}

func (e *DiffEmitter) writeCursorVisibilityDelta(
	b *bytes.Buffer,
	sh *shadowState,
) {
	if sh.cursorVisible == e.chrome.cursorVisible {
		return
	}
	if sh.cursorVisible {
		b.WriteString(ansi.SetMode(ansi.DECMode(decModeCursorVisible)))
		return
	}
	b.WriteString(ansi.ResetMode(ansi.DECMode(decModeCursorVisible)))
}

func (e *DiffEmitter) writeCursorShapeDelta(
	b *bytes.Buffer,
	sh *shadowState,
) {
	c := &e.chrome
	styleChanged := sh.cursorShape != c.cursorShape || sh.cursorBlink != c.cursorBlink
	changed := !c.cursorShapeSet || styleChanged
	switch {
	case sh.cursorShapeSet && changed:
		b.WriteString(ansi.SetCursorStyle(cursorStyleCode(sh)))
	case !sh.cursorShapeSet && c.cursorShapeSet:
		b.WriteString(ansi.SetCursorStyle(cursorStyleDefault))
	}
}

func (e *DiffEmitter) writeForegroundDelta(
	b *bytes.Buffer,
	sh *shadowState,
) {
	c := &e.chrome
	changed := !c.fgSet || !colorsEqual(sh.fg, c.fg)
	switch {
	case sh.fgSet && changed:
		b.WriteString(oscColor(oscCodeForeground, sh.fg))
	case !sh.fgSet && c.fgSet:
		b.WriteString(ansi.ResetForegroundColor)
	}
}

func (e *DiffEmitter) writeBackgroundDelta(
	b *bytes.Buffer,
	sh *shadowState,
) {
	c := &e.chrome
	changed := !c.bgSet || !colorsEqual(sh.bg, c.bg)
	switch {
	case sh.bgSet && changed:
		b.WriteString(oscColor(oscCodeBackground, sh.bg))
	case !sh.bgSet && c.bgSet:
		b.WriteString(ansi.ResetBackgroundColor)
	}
}

func (e *DiffEmitter) writeCursorColorDelta(
	b *bytes.Buffer,
	sh *shadowState,
) {
	c := &e.chrome
	changed := !c.cursorColorSet || !colorsEqual(sh.cursorColor, c.cursorColor)
	switch {
	case sh.cursorColorSet && changed:
		b.WriteString(oscColor(oscCodeCursorColor, sh.cursorColor))
	case !sh.cursorColorSet && c.cursorColorSet:
		b.WriteString(ansi.ResetCursorColor)
	}
}
