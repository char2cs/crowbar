package spawnlaunch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type launcherFunc func(
	ctx context.Context,
	argv []string,
	env []string,
	dir string,
) (
	port.Process,
	error,
)

func (f launcherFunc) Launch(
	ctx context.Context,
	argv []string,
	env []string,
	dir string,
) (
	port.Process,
	error,
) {
	return f(ctx, argv, env, dir)
}
