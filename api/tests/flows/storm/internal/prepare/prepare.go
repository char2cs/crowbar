package prepare

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

type Prepare func(ctx context.Context, env link.Env, world scene.World) (scene.World, error)

func (p Prepare) Run(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	if p == nil {
		return world, nil
	}
	return p(ctx, env, world)
}
