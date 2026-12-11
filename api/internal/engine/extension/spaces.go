package extension

import "context"

func (e *Extension) SpaceOpened(
	spaceID string,
) {
	e.opened.add(spaceID)
	e.timers.Open(spaceID)
}

func (e *Extension) SpaceClosed(
	ctx context.Context,
	spaceID string,
) error {
	e.opened.remove(spaceID)
	e.timers.Close(spaceID)
	return e.decorations.CloseSpace(ctx, spaceID)
}
