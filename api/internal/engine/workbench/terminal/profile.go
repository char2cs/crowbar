package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
)

type Profile = catalog.Profile

func (e *Engine) ListProfiles(
	ctx context.Context,
) (
	[]Profile,
	error,
) {
	return e.catalog.Profiles(ctx)
}

func (e *Engine) GetProfile(
	ctx context.Context,
	id string,
) (
	Profile,
	error,
) {
	return e.catalog.Profile(ctx, id)
}

func (e *Engine) CreateProfile(
	ctx context.Context,
	profile Profile,
) (
	Profile,
	error,
) {
	return e.catalog.Create(ctx, profile)
}

func (e *Engine) UpdateProfile(
	ctx context.Context,
	profile Profile,
) (
	Profile,
	error,
) {
	return e.catalog.Update(ctx, profile)
}

func (e *Engine) DeleteProfile(
	ctx context.Context,
	id string,
) error {
	return e.catalog.Delete(ctx, id)
}
