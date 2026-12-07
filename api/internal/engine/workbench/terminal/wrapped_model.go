package terminal

import (
	"image/color"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

type wrappedModel struct {
	model.TerminalModel
}

func (w *wrappedModel) SetDefaultColors(
	bg color.Color,
	fg color.Color,
) {
	if themed, ok := w.Input.(model.ThemeAware); ok {
		themed.SetDefaultColors(bg, fg)
	}
}

func (w *wrappedModel) ThemeNotifyEnabled() bool {
	themed, ok := w.Input.(model.ThemeAware)
	return ok && themed.ThemeNotifyEnabled()
}

func (w *wrappedModel) ScreenText() string {
	reader, ok := w.Input.(model.ScreenReader)
	if !ok {
		return ""
	}
	return reader.ScreenText()
}

func (w *wrappedModel) ScreenState() session.ScreenState {
	reader, ok := w.Input.(model.ScreenStateReader)
	if !ok {
		return session.ScreenState{}
	}
	return session.ScreenState(reader.ScreenState())
}

func (w *wrappedModel) Degraded() bool {
	health, ok := w.Input.(model.Health)
	return ok && health.Degraded()
}

func (w *wrappedModel) ParsePanics() int {
	health, ok := w.Input.(model.Health)
	if !ok {
		return 0
	}
	return health.ParsePanics()
}
