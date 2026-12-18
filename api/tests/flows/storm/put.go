package storm

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func Put(
	ctx context.Context,
	env Env,
	route Route,
	put Replace,
) (
	err error,
) {
	world, err := Seed(ctx, env)
	if err == nil {
		world, err = put.Prepare.run(ctx, env, world)
	}
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	request, err := env.Resolver.Resolve(daemon.V1, route.Action, put.Args(world))
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	if err = replaced(ctx, env, route, request, "first"); err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	stored, err := observed(ctx, env, world, put)
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	if err = replaced(ctx, env, route, request, "second"); err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	again, err := observed(ctx, env, world, put)
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	return sameStored(route.Action, stored, again)
}

func replaced(
	ctx context.Context,
	env Env,
	route Route,
	request binding.Request,
	call string,
) error {
	response, err := env.Caller.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("%s call: %w", call, err)
	}
	if err = Reached(route.Action, response); err != nil {
		return fmt.Errorf("%s call: %w", call, err)
	}
	return nil
}

func observed(
	ctx context.Context,
	env Env,
	world World,
	put Replace,
) (
	seen []string,
	err error,
) {
	if seen, err = Identities(ctx, env, world); err != nil {
		return nil, err
	}
	var args map[string]any
	if put.ReadArgs != nil {
		args = put.ReadArgs(world)
	}
	read, err := Observe(ctx, env, put.Read, args)
	if err != nil {
		return nil, err
	}
	return slices.Concat(seen, read), nil
}
