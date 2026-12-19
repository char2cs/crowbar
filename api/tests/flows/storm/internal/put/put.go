package put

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
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

func Check(
	ctx context.Context,
	env link.Env,
	route route.Route,
	put suite.Replace,
) (
	err error,
) {
	world, err := suite.Seed(ctx, env)
	if err == nil {
		world, err = put.Prepare.Run(ctx, env, world)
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
	return suite.SameStored(route.Action, stored, again)
}

func replaced(
	ctx context.Context,
	env link.Env,
	route route.Route,
	request binding.Request,
	call string,
) error {
	response, err := env.Caller.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("%s call: %w", call, err)
	}
	if err = suite.Reached(route.Action, response); err != nil {
		return fmt.Errorf("%s call: %w", call, err)
	}
	return nil
}

func observed(
	ctx context.Context,
	env link.Env,
	world scene.World,
	put suite.Replace,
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
