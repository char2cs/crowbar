package model

import (
	"slices"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type TerminalProfileView struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Shell            string   `json:"shell,omitempty"`
	StartupDirectory string   `json:"startupDirectory,omitempty"`
	StartupCommands  []string `json:"startupCommands"`
	Icon             string   `json:"icon,omitempty"`
	Color            string   `json:"color,omitempty"`
}

func TerminalProfileViewOf(
	source workbench.Profile,
) TerminalProfileView {
	return TerminalProfileView{
		ID:               source.ID,
		Name:             source.Name,
		Shell:            source.Shell,
		StartupDirectory: source.StartupDirectory,
		StartupCommands:  slices.Clone(source.StartupCommands),
		Icon:             source.Icon,
		Color:            source.Color,
	}
}

func TerminalProfileViewsOf(
	sources []workbench.Profile,
) (
	views []TerminalProfileView,
) {
	views = make([]TerminalProfileView, 0, len(sources))
	for _, source := range sources {
		views = append(views, TerminalProfileViewOf(source))
	}
	return views
}
