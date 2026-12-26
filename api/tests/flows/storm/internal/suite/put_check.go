package suite

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/prepare"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

func Check(
	ctx context.Context,
	env link.Env,
	way route.Route,
	put Replace,
) (
	err error,
) {
	world, err := Seed(ctx, env)
	if err == nil {
		world, err = put.Prepare.Run(ctx, env, world)
	}
	if err != nil {
		return fmt.Errorf("storm put %s: %w", way.Action, err)
	}
	request, err := env.Resolver.Resolve(daemon.V1, way.Action, put.Args(world))
	if err != nil {
		return fmt.Errorf("storm put %s: %w", way.Action, err)
	}
	if err = replaced(ctx, env, way, request, "first"); err != nil {
		return fmt.Errorf("storm put %s: %w", way.Action, err)
	}
	stored, err := observed(ctx, env, world, put)
	if err != nil {
		return fmt.Errorf("storm put %s: %w", way.Action, err)
	}
	if err = replaced(ctx, env, way, request, "second"); err != nil {
		return fmt.Errorf("storm put %s: %w", way.Action, err)
	}
	again, err := observed(ctx, env, world, put)
	if err != nil {
		return fmt.Errorf("storm put %s: %w", way.Action, err)
	}
	return SameStored(way.Action, stored, again)
}

func replaced(
	ctx context.Context,
	env link.Env,
	way route.Route,
	request binding.Request,
	call string,
) error {
	response, err := env.Caller.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("%s call: %w", call, err)
	}
	if err = Reached(way.Action, response); err != nil {
		return fmt.Errorf("%s call: %w", call, err)
	}
	return nil
}

func observed(
	ctx context.Context,
	env link.Env,
	world scene.World,
	put Replace,
) (
	seen []string,
	err error,
) {
	if seen, err = prepare.Identities(ctx, env, world); err != nil {
		return nil, err
	}
	var args map[string]any
	if put.ReadArgs != nil {
		args = put.ReadArgs(world)
	}
	read, err := prepare.Observe(ctx, env, put.Read, args)
	if err != nil {
		return nil, err
	}
	return slices.Concat(seen, read), nil
}
