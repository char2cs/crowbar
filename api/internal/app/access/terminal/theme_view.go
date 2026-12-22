package terminal

import (
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func themeOf(
	source terminalview.ThemeView,
) workbench.Theme {
	return workbench.Theme{
		Background: source.Background,
		Foreground: source.Foreground,
	}
}

func themeViewOf(
	source workbench.Theme,
) terminalview.ThemeView {
	return terminalview.ThemeView{
		Background: source.Background,
		Foreground: source.Foreground,
	}
}
