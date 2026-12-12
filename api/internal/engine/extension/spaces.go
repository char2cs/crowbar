package extension

import (
	"context"
	"fmt"
)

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

func (e *Extension) callIn(
	ctx context.Context,
	spaceID string,
) (
	call CallContext,
	err error,
) {
	held, err := e.spaces.Get(ctx, spaceID)
	if err != nil {
		return call, fmt.Errorf("extension: read space %s: %w", spaceID, err)
	}
	call.SpaceID = held.ID
	call.SpaceRoot = held.Root
	return call, nil
}
