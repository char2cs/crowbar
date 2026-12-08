package terminal

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/model"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func profileOf(
	source model.TerminalProfileView,
) workbench.Profile {
	return workbench.Profile{
		ID:               source.ID,
		Name:             source.Name,
		Shell:            source.Shell,
		StartupDirectory: source.StartupDirectory,
		StartupCommands:  slices.Clone(source.StartupCommands),
		Icon:             source.Icon,
		Color:            source.Color,
	}
}

func profileViewOf(
	source workbench.Profile,
) model.TerminalProfileView {
	return model.TerminalProfileView{
		ID:               source.ID,
		Name:             source.Name,
		Shell:            source.Shell,
		StartupDirectory: source.StartupDirectory,
		StartupCommands:  slices.Clone(source.StartupCommands),
		Icon:             source.Icon,
		Color:            source.Color,
	}
}

func profileViewsOf(
	sources []workbench.Profile,
) (
	views []model.TerminalProfileView,
) {
	views = make([]model.TerminalProfileView, 0, len(sources))
	for _, source := range sources {
		views = append(views, profileViewOf(source))
	}
	return views
}
