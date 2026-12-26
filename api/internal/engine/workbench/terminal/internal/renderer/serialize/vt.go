package serialize

import (
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/line"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/sequence"
)

const eraseEntireDisplay = 2

const decstr = "\x1b[!p"

const deckpam = "\x1b="

func VT(
	m screen.Screen,
) []byte {
	observed, ok := m.Input.(capability.Observed)
	if !ok {
		return nil
	}
	var b strings.Builder
	observed.ReconcileAltScreen()
	emu := observed.Emulator()
	alt := emu.IsAltScreen()
	sh := observed.Shadow()
	cols, rows := emu.Width(), emu.Height()

	writePreamble(&b, sh)
	if alt {
		b.WriteString(ansi.SetMode(ansi.DECMode(decmode.DecModeAltScreen1049)))
	}
	b.WriteString(ansi.EraseDisplay(eraseEntireDisplay))
	b.WriteString(ansi.CursorPosition(1, 1))
	if !alt {
		writeScrollback(&b, emu, cols)
	}
	writeScreen(&b, emu, cols, rows)
	writeModes(&b, sh, rows)
	writeCursor(&b, emu, sh)
	writeChrome(&b, sh)

	b.WriteString(ansi.ResetStyle)
	return []byte(b.String())
}

func writePreamble(
	b *strings.Builder,
	sh *decmode.State,
) {
	b.WriteString(decstr)
	b.WriteString(ansi.SetMode(ansi.DECMode(decmode.DecModeAutowrap)))
	if sh.FgSet {
		b.WriteString(sequence.OSCColor(sequence.OSCCodeForeground, sh.Fg))
	}
	if sh.BgSet {
		b.WriteString(sequence.OSCColor(sequence.OSCCodeBackground, sh.Bg))
	}
	if sh.CursorColorSet {
		b.WriteString(sequence.OSCColor(sequence.OSCCodeCursorColor, sh.CursorColor))
	}
}

func writeScrollback(
	b *strings.Builder,
	emu emulator.Emulator,
	cols int,
) {
	var buf []byte
	n := emu.ScrollbackLen()
	for i := range n {
		next := line.RowChainNext(emu, 0)
		if i < n-1 {
			next = line.ScrollbackChainNext(emu, i+1)
		}
		wrapped := line.RowWrap(emu.ScrollbackRowWrapped(i))
		buf = line.AppendChainRow(buf[:0], emu.ScrollbackLine(i), cols, wrapped, next, sequence.LineBreak)
		b.Write(buf)
	}
}

func writeScreen(
	b *strings.Builder,
	emu emulator.Emulator,
	cols int,
	rows int,
) {
	var buf []byte
	var scratch []uv.Cell
	for y := range rows {
		brk := sequence.LineBreak
		if y == rows-1 {
			brk = ""
		}
		scratch = line.SnapshotRowInto(emu, scratch, cols, y)
		buf = line.AppendChainRow(buf[:0], scratch, cols, line.RowWrap(emu.RowWrapped(y)), line.RowChainNext(emu, y+1), brk)
		b.Write(buf)
	}
}

func writeModes(
	b *strings.Builder,
	sh *decmode.State,
	rows int,
) {
	for _, mode := range sequence.SerializedModeOrder() {
		if sh.Modes[mode] {
			b.WriteString(ansi.SetMode(ansi.DECMode(mode)))
		}
	}
	if sh.KeypadApplication {
		b.WriteString(deckpam)
	}
	if on, ok := sh.Modes[decmode.DecModeAutowrap]; ok && !on {
		b.WriteString(ansi.ResetMode(ansi.DECMode(decmode.DecModeAutowrap)))
	}
	writeCharset(b, sh)
	regionIsDefault := sh.ScrollTop == 1 && sh.ScrollBottom == rows
	if sh.ScrollRegionSet && !regionIsDefault {
		b.WriteString(ansi.SetTopBottomMargins(sh.ScrollTop, sh.ScrollBottom))
	}
}

func writeCursor(
	b *strings.Builder,
	emu emulator.Emulator,
	sh *decmode.State,
) {
	origin := sh.Modes[decmode.DecModeOrigin]
	if origin {
		b.WriteString(ansi.SetMode(ansi.DECMode(decmode.DecModeOrigin)))
	}
	pos := emu.CursorPosition()
	row, col := pos.Y+1, pos.X+1
	if origin {
		row -= originTop(sh) - 1
	}
	b.WriteString(ansi.CursorPosition(col, row))
}

func originTop(
	sh *decmode.State,
) int {
	if sh.ScrollRegionSet {
		return sh.ScrollTop
	}
	return 1
}

func writeChrome(
	b *strings.Builder,
	sh *decmode.State,
) {
	if sh.CursorShapeSet {
		b.WriteString(ansi.SetCursorStyle(sequence.CursorStyleCode(sh)))
	}
	writeCursorVisibility(b, sh)
	if icon := sequence.SanitizeOSCText(sh.IconName); icon != "" {
		b.WriteString(sequence.OSCTitle(sequence.OSCCodeIcon, icon))
	}
	if title := sequence.SanitizeOSCText(sh.Title); title != "" {
		b.WriteString(sequence.OSCTitle(sequence.OSCCodeTitle, title))
	}
}

func writeCursorVisibility(
	b *strings.Builder,
	sh *decmode.State,
) {
	if sh.CursorVisible {
		b.WriteString(ansi.SetMode(ansi.DECMode(decmode.DecModeCursorVisible)))
		return
	}
	b.WriteString(ansi.ResetMode(ansi.DECMode(decmode.DecModeCursorVisible)))
}

func writeCharset(
	b *strings.Builder,
	sh *decmode.State,
) {
	g1set := sh.G1 != decmode.CharsetASCII
	if sh.G0 != decmode.CharsetASCII {
		b.WriteString("\x1b(" + string(rune(sh.G0)))
	}
	if g1set {
		b.WriteString("\x1b)" + string(rune(sh.G1)))
	}
	switch {
	case sh.GlLock == 1:
		b.WriteByte(sequence.ControlShiftOut)
	case g1set:
		b.WriteByte(sequence.ControlShiftIn)
	}
}
