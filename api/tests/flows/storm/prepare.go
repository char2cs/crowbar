package storm

import "context"

type Prepare func(ctx context.Context, env Env, world World) (World, error)

func (p Prepare) run(
	ctx context.Context,
	env Env,
	world World,
) (
	World,
	error,
) {
	if p == nil {
		return world, nil
	}
	return p(ctx, env, world)
}
