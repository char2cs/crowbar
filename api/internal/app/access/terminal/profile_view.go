package terminal

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func profileOf(
	source terminalview.ProfileView,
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
) terminalview.ProfileView {
	return terminalview.ProfileView{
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
	views []terminalview.ProfileView,
) {
	views = make([]terminalview.ProfileView, 0, len(sources))
	for _, source := range sources {
		views = append(views, profileViewOf(source))
	}
	return views
}
