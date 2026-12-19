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
