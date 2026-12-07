package model

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type TerminalThemeView struct {
	Background string `json:"bg"`
	Foreground string `json:"fg"`
}

func TerminalThemeViewOf(
	source workbench.Theme,
) TerminalThemeView {
	return TerminalThemeView{
		Background: source.Background,
		Foreground: source.Foreground,
	}
}
