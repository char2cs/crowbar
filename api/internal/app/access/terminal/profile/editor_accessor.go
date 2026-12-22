package profile

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type editorAccessor struct {
	engine Writer
}

func NewEditor(
	engine Writer,
) Editor {
	return editorAccessor{engine: engine}
}

func (p editorAccessor) Create(
	ctx context.Context,
	profile terminalview.ProfileView,
) (
	terminalview.ProfileView,
	error,
) {
	created, err := p.engine.CreateProfile(ctx, profileOf(profile))
	if err != nil {
		return terminalview.ProfileView{}, err
	}
	return profileViewOf(created), nil
}

func (p editorAccessor) Update(
	ctx context.Context,
	profile terminalview.ProfileView,
) (
	terminalview.ProfileView,
	error,
) {
	updated, err := p.engine.UpdateProfile(ctx, profileOf(profile))
	if err != nil {
		return terminalview.ProfileView{}, err
	}
	return profileViewOf(updated), nil
}

func (p editorAccessor) Delete(
	ctx context.Context,
	id string,
) error {
	return p.engine.DeleteProfile(ctx, id)
}

func profileOf(
	source terminalview.ProfileView,
) terminal.Profile {
	return terminal.Profile{
		ID:               source.ID,
		Name:             source.Name,
		Shell:            source.Shell,
		StartupDirectory: source.StartupDirectory,
		StartupCommands:  slices.Clone(source.StartupCommands),
		Icon:             source.Icon,
		Color:            source.Color,
	}
}
