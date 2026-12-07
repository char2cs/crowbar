package terminal

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func themeViewOf(
	source workbench.Theme,
) model.TerminalThemeView {
	return model.TerminalThemeView{
		Background: source.Background,
		Foreground: source.Foreground,
	}
}
