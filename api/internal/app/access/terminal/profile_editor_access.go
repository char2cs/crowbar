package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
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
	profile workbench.Profile,
) (
	workbench.Profile,
	error,
) {
	return p.engine.CreateProfile(ctx, profile)
}

func (p profileEditorAccess) Update(
	ctx context.Context,
	profile workbench.Profile,
) (
	workbench.Profile,
	error,
) {
	return p.engine.UpdateProfile(ctx, profile)
}

func (p profileEditorAccess) Delete(
	ctx context.Context,
	id string,
) error {
	return p.engine.DeleteProfile(ctx, id)
}
