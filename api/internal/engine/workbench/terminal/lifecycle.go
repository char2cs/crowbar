package terminal

import "context"

func (e *Engine) Kill(
	ctx context.Context,
	sessionID string,
) error {
	return e.life.Kill(ctx, sessionID)
}

func (e *Engine) TerminateGraceful(
	ctx context.Context,
	sessionID string,
) error {
	return e.life.TerminateGraceful(ctx, sessionID)
}

func (e *Engine) KillForThread(
	ctx context.Context,
	threadID string,
) {
	e.life.KillThread(ctx, threadID)
}

func (e *Engine) Suspend(
	ctx context.Context,
	sessionID string,
) error {
	e.life.Suspend(ctx, sessionID)
	return nil
}

func (e *Engine) Shutdown(
	ctx context.Context,
) {
	e.maint.Stop()
	e.life.Shutdown(ctx)
}
