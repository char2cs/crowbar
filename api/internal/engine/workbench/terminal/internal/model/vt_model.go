package model

import (
	"image/color"
	"log/slog"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
)

const bytesPerCell = 16

const foregroundResetTeardown = "\x1b[?1049l\x1b[?47l\x1b[?1047l" +
	"\x1b[?1l\x1b[?6l" +
	"\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1004l\x1b[?1006l\x1b[?1015l" +
	"\x1b[?7h\x1b[?25h\x1b[?2004l\x1b>" +
	"\x1b(B\x1b)B\x0f"

type vtModel struct {
	emu             emulator
	newEmulator     emulatorFactory
	shadow          shadowState
	scrollbackLines int
	degraded        bool
	parsePanics     int
	altDesyncWarned bool

	escanState   int
	escanParams  []byte
	escanPrivate bool
	escanOSC     []byte

	stripState    int
	stripWithheld []byte
	stripCode     []byte

	responseSink func(p []byte)

	themeBg, themeFg color.Color

	themeNotify bool
}

var (
	_ Input             = (*vtModel)(nil)
	_ Geometry          = (*vtModel)(nil)
	_ Resources         = (*vtModel)(nil)
	_ Titled            = (*vtModel)(nil)
	_ Health            = (*vtModel)(nil)
	_ ThemeAware        = (*vtModel)(nil)
	_ ScreenReader      = (*vtModel)(nil)
	_ ScreenStateReader = (*vtModel)(nil)
)

func newVTModel(
	cols int,
	rows int,
	scrollbackLines int,
	newEmulator emulatorFactory,
) (m *vtModel) {
	m = &vtModel{
		shadow:          newShadowState(),
		scrollbackLines: scrollbackLines,
		newEmulator:     newEmulator,
	}
	m.emu = m.buildEmu(cols, rows)
	return m
}

func (m *vtModel) buildEmu(
	cols int,
	rows int,
) emulator {
	return m.newEmulator(cols, rows, m.callbacks(), m.scrollbackLines)
}

func (m *vtModel) callbacks() vt.Callbacks {
	return vt.Callbacks{
		AltScreen:        func(on callbackToggle) { m.shadow.altScreen = on },
		CursorVisibility: func(visible callbackToggle) { m.shadow.cursorVisible = visible },
		CursorStyle: func(
			style vt.CursorStyle,
			blink callbackToggle,
		) {
			m.shadow.cursorShape, m.shadow.cursorBlink = style, blink
			m.shadow.cursorShapeSet = true
		},
		EnableMode:      m.observeEnable,
		DisableMode:     m.observeDisable,
		ForegroundColor: func(c color.Color) { m.observeDefaultColor(colorSlotForeground, c) },
		BackgroundColor: func(c color.Color) { m.observeDefaultColor(colorSlotBackground, c) },
		CursorColor:     func(c color.Color) { m.observeDefaultColor(colorSlotCursor, c) },
	}
}

func (m *vtModel) observeEnable(
	mode ansi.Mode,
) {
	dm, ok := mode.(ansi.DECMode)
	if !ok {
		return
	}
	switch dm.Mode() {
	case decModeNumericKeypad:
		m.shadow.keypadApplication = true
	case decModeThemeNotify:
		m.themeNotify = true
	default:
		m.shadow.enableMode(dm.Mode())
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
	case decModeNumericKeypad:
		m.shadow.keypadApplication = false
	case decModeThemeNotify:
		m.themeNotify = false
	default:
		m.shadow.disableMode(dm.Mode())
	}
}

func (m *vtModel) observeDefaultColor(
	slot int,
	c color.Color,
) {
	if c == nil {
		m.shadow.clearDefaultColor(slot)
		return
	}
	m.shadow.setDefaultColor(slot, c)
}

func (m *vtModel) Write(
	p []byte,
) {
	defer m.recoverParsePanic()
	m.emu.Write(m.stripOSCTitles(p))
	m.scanCharsetAndRegion(p)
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
	m.shadow.resetTransientModes()
	m.resetEscan()
	m.resetStrip()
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
	m.shadow.clearScrollRegion()
}

func (m *vtModel) OnForegroundReset() {
	m.emu.Write([]byte(foregroundResetTeardown))
	m.shadow.resetTransientModes()
	m.themeNotify = false
}

func (m *vtModel) Title() string {
	return m.shadow.title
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

func (m *vtModel) reconcileAltScreen() {
	alt := m.emu.IsAltScreen()
	if m.shadow.altScreen == alt {
		return
	}
	m.shadow.altScreen = alt
	m.degraded = true
	if m.altDesyncWarned {
		return
	}
	m.altDesyncWarned = true
	slog.Warn("terminal: alt-screen shadow desync; reconciled to emulator", "component", "terminal", "alt", alt)
}

func (m *vtModel) Close() {
	m.emu.Close()
	m.shadow = newShadowState()
}

func (m *vtModel) Degraded() bool {
	return m.degraded
}

func (m *vtModel) ParsePanics() int {
	return m.parsePanics
}
