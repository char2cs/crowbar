package vtscreen

import (
	"image/color"
	"log/slog"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/escape"
)

const bytesPerCell = 16

const foregroundResetTeardown = "\x1b[?1049l\x1b[?47l\x1b[?1047l" +
	"\x1b[?1l\x1b[?6l" +
	"\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1004l\x1b[?1006l\x1b[?1015l" +
	"\x1b[?7h\x1b[?25h\x1b[?2004l\x1b>" +
	"\x1b(B\x1b)B\x0f"

type vtModel struct {
	emu             emulator.Emulator
	newEmulator     emulator.Factory
	shadow          decmode.State
	scrollbackLines int
	degraded        bool
	parsePanics     int
	altDesyncWarned bool

	scanner  *escape.Scanner
	stripper escape.Stripper

	responseSink func(p []byte)

	themeBg, themeFg color.Color

	themeNotify bool
}

var (
	_ screen.Input                 = (*vtModel)(nil)
	_ screen.Geometry              = (*vtModel)(nil)
	_ screen.Resources             = (*vtModel)(nil)
	_ screen.Titled                = (*vtModel)(nil)
	_ capability.Health            = (*vtModel)(nil)
	_ capability.ThemeAware        = (*vtModel)(nil)
	_ capability.ScreenReader      = (*vtModel)(nil)
	_ capability.ScreenStateReader = (*vtModel)(nil)
	_ capability.Observed          = (*vtModel)(nil)
	_ capability.Unfinished        = (*vtModel)(nil)
)

func newVTModel(
	cols int,
	rows int,
	scrollbackLines int,
	newEmulator emulator.Factory,
) (m *vtModel) {
	m = &vtModel{
		shadow:          decmode.New(),
		scrollbackLines: scrollbackLines,
		newEmulator:     newEmulator,
	}
	m.emu = m.buildEmu(cols, rows)
	m.scanner = escape.NewScanner(&m.shadow, m.emu.Height)
	return m
}

func (m *vtModel) buildEmu(
	cols int,
	rows int,
) emulator.Emulator {
	return m.newEmulator(cols, rows, m.callbacks(), m.scrollbackLines)
}

func (m *vtModel) callbacks() vt.Callbacks {
	return vt.Callbacks{
		AltScreen:        m.observeAltScreen,
		CursorVisibility: m.observeCursorVisibility,
		CursorStyle:      m.observeCursorStyle,
		EnableMode:       m.observeEnable,
		DisableMode:      m.observeDisable,
		ForegroundColor:  func(c color.Color) { m.observeDefaultColor(decmode.ColorSlotForeground, c) },
		BackgroundColor:  func(c color.Color) { m.observeDefaultColor(decmode.ColorSlotBackground, c) },
		CursorColor:      func(c color.Color) { m.observeDefaultColor(decmode.ColorSlotCursor, c) },
	}
}

func (m *vtModel) observeAltScreen(
	on bool,
) {
	m.shadow.AltScreen = on
}

func (m *vtModel) observeCursorVisibility(
	visible bool,
) {
	m.shadow.CursorVisible = visible
}

func (m *vtModel) observeCursorStyle(
	style vt.CursorStyle,
	blink bool,
) {
	m.shadow.CursorShape, m.shadow.CursorBlink = style, blink
	m.shadow.CursorShapeSet = true
}

func (m *vtModel) observeEnable(
	mode ansi.Mode,
) {
	dm, ok := mode.(ansi.DECMode)
	if !ok {
		return
	}
	switch dm.Mode() {
	case decmode.DecModeNumericKeypad:
		m.shadow.KeypadApplication = true
	case decmode.DecModeThemeNotify:
		m.themeNotify = true
	case decmode.DecModeSynchronized:
		m.shadow.Synchronized = true
	default:
		m.shadow.EnableMode(dm.Mode())
	}
}

func (m *vtModel) observeDisable(
	mode ansi.Mode,
) {
	dm, ok := mode.(ansi.DECMode)
	if !ok {
		return
	}
	switch dm.Mode() {
	case decmode.DecModeNumericKeypad:
		m.shadow.KeypadApplication = false
	case decmode.DecModeThemeNotify:
		m.themeNotify = false
	case decmode.DecModeSynchronized:
		m.shadow.Synchronized = false
	default:
		m.shadow.DisableMode(dm.Mode())
	}
}

func (m *vtModel) observeDefaultColor(
	slot int,
	c color.Color,
) {
	if c == nil {
		m.shadow.ClearDefaultColor(slot)
		return
	}
	m.shadow.SetDefaultColor(slot, c)
}

func (m *vtModel) Write(
	p []byte,
) {
	defer m.recoverParsePanic()
	m.emu.Write(m.stripper.Strip(p))
	m.scanner.Scan(p)
}

func (m *vtModel) recoverParsePanic() {
	if recover() == nil {
		return
	}
	m.recreateEmu(m.emu.Width(), m.emu.Height())
	m.degraded = true
	m.parsePanics++
}

func (m *vtModel) recreateEmu(
	cols int,
	rows int,
) {
	m.emu.Close()
	m.emu = m.buildEmu(cols, rows)
	if m.responseSink != nil {
		m.emu.SetResponseSink(m.responseSink)
	}
	m.applyThemeColors()
	m.shadow.ResetTransientModes()
	m.scanner.Reset()
	m.stripper.Reset()
}

func (m *vtModel) SetResponseSink(f func(p []byte)) {
	m.responseSink = f
	m.emu.SetResponseSink(f)
}

func (m *vtModel) Resize(
	cols int,
	rows int,
) {
	m.emu.Resize(cols, rows)
	m.shadow.ClearScrollRegion()
}

func (m *vtModel) OnForegroundReset() {
	m.emu.Write([]byte(foregroundResetTeardown))
	m.shadow.ResetTransientModes()
	m.themeNotify = false
}

func (m *vtModel) Title() string {
	return m.shadow.Title
}

func (m *vtModel) Cols() int {
	return m.emu.Width()
}

func (m *vtModel) Rows() int {
	return m.emu.Height()
}

func (m *vtModel) HeaderState() (
	cols int,
	rows int,
	alt bool,
	scrollbackLines int,
) {
	return m.emu.Width(), m.emu.Height(), m.emu.IsAltScreen(), m.scrollbackLines
}

func (m *vtModel) ModelBytes() int64 {
	cols, rows := m.emu.Width(), m.emu.Height()
	sb := m.emu.ScrollbackLen()
	return int64((cols*rows + sb*cols) * bytesPerCell)
}

func (m *vtModel) ReconcileAltScreen() {
	alt := m.emu.IsAltScreen()
	if m.shadow.AltScreen == alt {
		return
	}
	m.shadow.AltScreen = alt
	m.degraded = true
	if m.altDesyncWarned {
		return
	}
	m.altDesyncWarned = true
	slog.Warn("terminal: alt-screen shadow desync; reconciled to emulator", "component", "terminal", "alt", alt)
}

func (m *vtModel) Close() {
	m.emu.Close()
	m.shadow = decmode.New()
}

func (m *vtModel) Degraded() bool {
	return m.degraded
}

func (m *vtModel) ParsePanics() int {
	return m.parsePanics
}

func (m *vtModel) Emulator() emulator.Emulator {
	return m.emu
}

func (m *vtModel) Shadow() *decmode.State {
	return &m.shadow
}
