package terminal

import "context"

type reaperAccess struct {
	engine SessionKiller
}

func NewReaper(
	engine SessionKiller,
) Reaper {
	return reaperAccess{engine: engine}
}

func (r reaperAccess) Kill(
	ctx context.Context,
	sessionID string,
) error {
	return r.engine.Kill(ctx, sessionID)
}
