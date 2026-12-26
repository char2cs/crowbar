package spawnlaunch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

type launcherFunc func(
	ctx context.Context,
	argv []string,
	env []string,
	dir string,
) (
	process.Handle,
	error,
)

func (f launcherFunc) Launch(
	ctx context.Context,
	argv []string,
	env []string,
	dir string,
) (
	process.Handle,
	error,
) {
	return f(ctx, argv, env, dir)
}
