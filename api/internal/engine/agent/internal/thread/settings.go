package thread

import "context"

func (t *Thread) SetSurface(
	ctx context.Context,
	id string,
	surface string,
) error {
	return t.setting.SetSurface(ctx, id, surface)
}

func (t *Thread) SetSelection(
	ctx context.Context,
	id string,
	modelID string,
	effort string,
) error {
	return t.setting.SetSelection(ctx, id, modelID, effort)
}

func (t *Thread) SetPermissionLevel(
	ctx context.Context,
	id string,
	level string,
) error {
	return t.setting.SetPermissionLevel(ctx, id, level)
}
