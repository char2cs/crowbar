package storm

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const quietRounds = 10

var (
	ErrChangeEvent = errors.New("storm: the second replacing write emitted a change event")
	ErrNotQuiet    = errors.New("storm: the event stream never went quiet")
)

func StormPut(
	ctx context.Context,
	env Env,
	route Route,
	put Replace,
) (
	err error,
) {
	world, err := Seed(ctx, env)
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	feed, err := env.Watch(ctx, []string{"spaces", "space:" + world.SpaceID, "chat:" + world.ThreadID})
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	defer func() { err = errors.Join(err, feed.Close()) }()
	request, err := env.Resolver.Resolve(engine.V1, route.Action, put.Args(world))
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	if err = quiet(ctx, feed); err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	if err = replaced(ctx, env, route, request, "first"); err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	stored, err := observed(ctx, env, world, put)
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	if err = quiet(ctx, feed); err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	if err = replaced(ctx, env, route, request, "second"); err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	again, err := observed(ctx, env, world, put)
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	changes, err := feed.Settle(ctx)
	if err != nil {
		return fmt.Errorf("storm put %s: %w", route.Action, err)
	}
	return errors.Join(sameStored(route.Action, stored, again), emittedNone(route.Action, changes))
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

func quiet(
	ctx context.Context,
	feed Feed,
) error {
	for range quietRounds {
		changes, err := feed.Settle(ctx)
		if err != nil {
			return err
		}
		if changes == 0 {
			return nil
		}
	}
	return ErrNotQuiet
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

func emittedNone(
	action string,
	changes int,
) error {
	if changes == 0 {
		return nil
	}
	return fmt.Errorf("storm put %s: %d change events after the second call: %w", action, changes, ErrChangeEvent)
}
