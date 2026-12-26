package reaper

import "context"

type accessor struct {
	engine SessionKiller
}

func New(
	engine SessionKiller,
) Reaper {
	return accessor{engine: engine}
}

func (r accessor) Kill(
	ctx context.Context,
	sessionID string,
) error {
	return r.engine.Kill(ctx, sessionID)
}
