package terminal

import "context"

func (e *Engine) ListProfiles(
	ctx context.Context,
) (
	[]Profile,
	error,
) {
	return e.catalog.List(ctx)
}

func (e *Engine) GetProfile(
	ctx context.Context,
	id string,
) (
	Profile,
	error,
) {
	return e.catalog.Get(ctx, id)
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

func (e *Engine) HostTheme(
	ctx context.Context,
) (
	Theme,
	error,
) {
	return e.host.Get(ctx)
}

func (e *Engine) SetHostTheme(
	ctx context.Context,
	theme Theme,
) error {
	return e.host.Set(ctx, theme)
}
