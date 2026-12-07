package model

import (
	"fmt"
	"image/color"
	"strings"
	"unicode/utf8"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
)

const maxOSCTextRunes = 256

const eraseEntireDisplay = 2

const decstr = "\x1b[!p"

const deckpam = "\x1b="

const (
	oscCodeForeground  = 10
	oscCodeBackground  = 11
	oscCodeCursorColor = 12
)

const (
	lineBreak            = "\r\n"
	asciiDelete          = 0x7f
	c1ControlFirst       = 0x80
	c1ControlLast        = 0x9f
	asciiPrintableMin    = 0x20
	cursorStyleBlock     = 1
	cursorStyleUnderline = 3
	cursorStyleBar       = 5
	cursorStyleDefault   = 0
)

func serializedModeOrder() []int {
	return []int{
		decModeCursorKeys,
		decModeMouseNormal,
		decModeMouseButton,
		decModeMouseAny,
		decModeMouseSGR,
		decModeMouseURXVT,
		decModeFocusEvents,
		decModeBracketedPaste,
	}
}

func serializeVT(
	m TerminalModel,
) []byte {
	vm, ok := m.Input.(*vtModel)
	if !ok {
		return nil
	}
	var b strings.Builder
	vm.reconcileAltScreen()
	alt := vm.emu.IsAltScreen()
	sh := &vm.shadow
	cols, rows := vm.emu.Width(), vm.emu.Height()

	writePreamble(&b, sh)
	if alt {
		b.WriteString(ansi.SetMode(ansi.DECMode(decModeAltScreen1049)))
	}
	b.WriteString(ansi.EraseDisplay(eraseEntireDisplay))
	b.WriteString(ansi.CursorPosition(1, 1))
	if !alt {
		writeScrollback(&b, vm.emu, cols)
	}
	writeScreen(&b, vm.emu, cols, rows)
	writeModes(&b, sh, rows)
	writeCursor(&b, vm, sh)
	writeChrome(&b, sh)

	b.WriteString(ansi.ResetStyle)
	return []byte(b.String())
}

func writePreamble(
	b *strings.Builder,
	sh *shadowState,
) {
	b.WriteString(decstr)
	b.WriteString(ansi.SetMode(ansi.DECMode(decModeAutowrap)))
	if sh.fgSet {
		b.WriteString(oscColor(oscCodeForeground, sh.fg))
	}
	if sh.bgSet {
		b.WriteString(oscColor(oscCodeBackground, sh.bg))
	}
	if sh.cursorColorSet {
		b.WriteString(oscColor(oscCodeCursorColor, sh.cursorColor))
	}
}

func writeScrollback(
	b *strings.Builder,
	emu emulator,
	cols int,
) {
	var line []byte
	n := emu.ScrollbackLen()
	for i := range n {
		next := rowChainNext(emu, 0)
		if i < n-1 {
			next = scrollbackChainNext(emu, i+1)
		}
		wrapped := rowWrap(emu.ScrollbackRowWrapped(i))
		line = appendChainRow(line[:0], emu.ScrollbackLine(i), cols, wrapped, next, lineBreak)
		b.Write(line)
	}
}

func writeScreen(
	b *strings.Builder,
	emu emulator,
	cols int,
	rows int,
) {
	var line []byte
	var scratch []uv.Cell
	for y := range rows {
		brk := lineBreak
		if y == rows-1 {
			brk = ""
		}
		scratch = snapshotRowInto(emu, scratch, cols, y)
		line = appendChainRow(line[:0], scratch, cols, rowWrap(emu.RowWrapped(y)), rowChainNext(emu, y+1), brk)
		b.Write(line)
	}
}

func writeModes(
	b *strings.Builder,
	sh *shadowState,
	rows int,
) {
	for _, mode := range serializedModeOrder() {
		if sh.modes[mode] {
			b.WriteString(ansi.SetMode(ansi.DECMode(mode)))
		}
	}
	if sh.keypadApplication {
		b.WriteString(deckpam)
	}
	if on, ok := sh.modes[decModeAutowrap]; ok && !on {
		b.WriteString(ansi.ResetMode(ansi.DECMode(decModeAutowrap)))
	}
	writeCharset(b, sh)
	regionIsDefault := sh.scrollTop == 1 && sh.scrollBottom == rows
	if sh.scrollRegionSet && !regionIsDefault {
		b.WriteString(ansi.SetTopBottomMargins(sh.scrollTop, sh.scrollBottom))
	}
}

func writeCursor(
	b *strings.Builder,
	vm *vtModel,
	sh *shadowState,
) {
	origin := sh.modes[decModeOrigin]
	if origin {
		b.WriteString(ansi.SetMode(ansi.DECMode(decModeOrigin)))
	}
	pos := vm.emu.CursorPosition()
	row, col := pos.Y+1, pos.X+1
	if origin {
		row -= originTop(sh) - 1
	}
	b.WriteString(ansi.CursorPosition(col, row))
}

func originTop(
	sh *shadowState,
) int {
	if sh.scrollRegionSet {
		return sh.scrollTop
	}
	return 1
}

func writeChrome(
	b *strings.Builder,
	sh *shadowState,
) {
	if sh.cursorShapeSet {
		b.WriteString(ansi.SetCursorStyle(cursorStyleCode(sh)))
	}
	writeCursorVisibility(b, sh)
	if icon := sanitizeOSCText(sh.iconName); icon != "" {
		b.WriteString(oscTitleSeq(oscCodeIcon, icon))
	}
	if title := sanitizeOSCText(sh.title); title != "" {
		b.WriteString(oscTitleSeq(oscCodeTitle, title))
	}
}

func writeCursorVisibility(
	b *strings.Builder,
	sh *shadowState,
) {
	if sh.cursorVisible {
		b.WriteString(ansi.SetMode(ansi.DECMode(decModeCursorVisible)))
		return
	}
	b.WriteString(ansi.ResetMode(ansi.DECMode(decModeCursorVisible)))
}

func oscTitleSeq(
	code int,
	sanitized string,
) string {
	return fmt.Sprintf("\x1b]%d;%s\x1b\\", code, sanitized)
}

func writeCharset(
	b *strings.Builder,
	sh *shadowState,
) {
	g1set := sh.g1 != charsetASCII
	if sh.g0 != charsetASCII {
		b.WriteString("\x1b(" + string(rune(sh.g0)))
	}
	if g1set {
		b.WriteString("\x1b)" + string(rune(sh.g1)))
	}
	switch {
	case sh.glLock == 1:
		b.WriteByte(controlShiftOut)
	case g1set:
		b.WriteByte(controlShiftIn)
	}
}

func oscColor(
	code int,
	c color.Color,
) string {
	return fmt.Sprintf("\x1b]%d;%s\x1b\\", code, formatColor(c))
}

func formatColor(
	c color.Color,
) string {
	r, g, bl, _ := c.RGBA()
	return fmt.Sprintf("rgb:%04x/%04x/%04x", r, g, bl)
}

func cursorStyleCode(
	sh *shadowState,
) int {
	base := cursorStyleBase(sh.cursorShape)
	if !sh.cursorBlink {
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

func sanitizeOSCText(
	s string,
) string {
	out := make([]rune, 0, len(s))
	for i := 0; i < len(s) && len(out) < maxOSCTextRunes; {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if printableOSCRune(r, size) {
			out = append(out, r)
		}
	}
	return string(out)
}

func printableOSCRune(
	r rune,
	size int,
) bool {
	if r == utf8.RuneError && size == 1 {
		return false
	}
	isControl := r < asciiPrintableMin || r == asciiDelete
	isC1 := r >= c1ControlFirst && r <= c1ControlLast
	return !isControl && !isC1
}
