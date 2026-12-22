package profile

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type profilesAccessor struct {
	engine Reader
}

func NewProfiles(
	engine Reader,
) Profiles {
	return profilesAccessor{engine: engine}
}

func (p profilesAccessor) List(
	ctx context.Context,
) (
	[]terminalview.ProfileView,
	error,
) {
	profiles, err := p.engine.ListProfiles(ctx)
	if err != nil {
		return nil, err
	}
	return profileViewsOf(profiles), nil
}

func (p profilesAccessor) Profile(
	ctx context.Context,
	id string,
) (
	terminalview.ProfileView,
	error,
) {
	profile, err := p.engine.GetProfile(ctx, id)
	if err != nil {
		return terminalview.ProfileView{}, err
	}
	return profileViewOf(profile), nil
}

func profileViewOf(
	source terminal.Profile,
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
	sources []terminal.Profile,
) (
	views []terminalview.ProfileView,
) {
	views = make([]terminalview.ProfileView, 0, len(sources))
	for _, source := range sources {
		views = append(views, profileViewOf(source))
	}
	return views
}
