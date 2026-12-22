package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

type profileEditorAccess struct {
	engine ProfileWriter
}

func NewProfileEditor(
	engine ProfileWriter,
) ProfileEditor {
	return profileEditorAccess{engine: engine}
}

func (p profileEditorAccess) Create(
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

func (p profileEditorAccess) Update(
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

func (p profileEditorAccess) Delete(
	ctx context.Context,
	id string,
) error {
	return p.engine.DeleteProfile(ctx, id)
}
