package vtscreen

import "image/color"

func (m *vtModel) SetDefaultColors(
	bg color.Color,
	fg color.Color,
) {
	if bg != nil {
		m.themeBg = bg
		m.emu.SetDefaultBackgroundColor(bg)
	}
	if fg != nil {
		m.themeFg = fg
		m.emu.SetDefaultForegroundColor(fg)
	}
}

func (m *vtModel) ThemeNotifyEnabled() bool {
	return m.themeNotify
}

func (m *vtModel) applyThemeColors() {
	if m.themeBg != nil {
		m.emu.SetDefaultBackgroundColor(m.themeBg)
	}
	if m.themeFg != nil {
		m.emu.SetDefaultForegroundColor(m.themeFg)
	}
}
