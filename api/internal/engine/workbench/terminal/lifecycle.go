package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
)

func (e *Engine) Create(
	ctx context.Context,
	owner Owner,
	cwd string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	return e.birth.Create(ctx, entry.Owner(owner), cwd, profileID)
}

func (e *Engine) CreateCommand(
	ctx context.Context,
	spaceID string,
	cwd string,
	argv []string,
	env []string,
	onExit func(code int, screen string),
) (
	sessionID string,
	err error,
) {
	return e.birth.CreateCommand(ctx, spaceID, cwd, argv, env, onExit)
}

func (e *Engine) RestorePersisted(
	ctx context.Context,
) error {
	return e.birth.RestorePersisted(ctx)
}

func (e *Engine) Attach(
	ctx context.Context,
	sessionID string,
	reader InputReader,
	writer OutputWriter,
) error {
	return e.stream.Attach(ctx, sessionID, reader, writer)
}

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
