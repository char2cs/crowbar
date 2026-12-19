package suite

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/prepare"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

var (
	ErrSeed       = errors.New("storm: the engine refused to seed the world")
	ErrNotReached = errors.New("storm: the call never reached the route")
)

func Storm(
	ctx context.Context,
	env link.Env,
	route route.Route,
	build scene.Args,
) (
	err error,
) {
	world, err := Seed(ctx, env)
	provision := Provisions()[route.Action]
	if err == nil {
		world, err = provision.Prepare.Run(ctx, env, world)
	}
	if err != nil {
		return fmt.Errorf("storm %s: %w", route.Action, err)
	}
	request, err := env.Resolver.Resolve(daemon.V1, route.Action, build(world))
	if err != nil {
		return fmt.Errorf("storm %s: %w", route.Action, err)
	}
	key := uuid.NewString()
	first, err := link.Send(ctx, env.Caller, request, key)
	if err != nil {
		return fmt.Errorf("storm %s: first call: %w", route.Action, err)
	}
	if err = Reached(route.Action, first); err != nil {
		return fmt.Errorf("storm %s: first call: %w", route.Action, err)
	}
	if _, err = provision.Settle.Run(ctx, env, world); err != nil {
		return fmt.Errorf("storm %s: %w", route.Action, err)
	}
	stored, err := prepare.Identities(ctx, env, world)
	if err != nil {
		return fmt.Errorf("storm %s: %w", route.Action, err)
	}
	second, err := link.Send(ctx, env.Caller, request, key)
	if err != nil {
		return fmt.Errorf("storm %s: second call: %w", route.Action, err)
	}
	if err = Reached(route.Action, second); err != nil {
		return fmt.Errorf("storm %s: second call: %w", route.Action, err)
	}
	again, err := prepare.Identities(ctx, env, world)
	if err != nil {
		return fmt.Errorf("storm %s: %w", route.Action, err)
	}
	return errors.Join(SameStored(route.Action, stored, again), wrapped(route.Action, link.SameAnswer(first, second)))
}

func Reached(
	action string,
	response client.Response,
) error {
	if want, ok := Rejections()[action]; ok {
		if response.Status == want {
			return nil
		}
		return fmt.Errorf("reached: status %d %s, want %d: %w", response.Status, response.Body, want, ErrNotReached)
	}
	if response.Status < http.StatusOK || response.Status >= http.StatusMultipleChoices {
		return fmt.Errorf("reached: status %d %s: %w", response.Status, response.Body, ErrNotReached)
	}
	return nil
}

func SameStored(
	action string,
	first []string,
	second []string,
) error {
	if slices.Equal(first, second) {
		return nil
	}
	gone := slices.DeleteFunc(slices.Clone(first), func(entry string) bool { return slices.Contains(second, entry) })
	added := slices.DeleteFunc(slices.Clone(second), func(entry string) bool { return slices.Contains(first, entry) })
	return fmt.Errorf("storm %s: the second call removed %v and added %v: %w", action, gone, added, link.ErrEffect)
}

func wrapped(
	action string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("storm %s: %w", action, err)
}

func Seed(
	ctx context.Context,
	env link.Env,
) (
	world scene.World,
	err error,
) {
	if world.SpaceDir, err = env.NewDir(); err != nil {
		return scene.World{}, fmt.Errorf("seed: %w", err)
	}
	if world.SpareDir, err = env.NewDir(); err != nil {
		return scene.World{}, fmt.Errorf("seed: %w", err)
	}
	created, err := callOK(ctx, env, "space.create", map[string]any{"name": uuid.NewString(), "path": world.SpaceDir})
	if err != nil {
		return scene.World{}, err
	}
	var space struct {
		ID string `json:"id"`
	}
	if err = created.Data(&space); err != nil || space.ID == "" {
		return scene.World{}, fmt.Errorf("seed space.create: answer %s: %w", created.Body, ErrSeed)
	}
	world.SpaceID = space.ID
	world.ThreadID = uuid.NewString()
	if _, err = callOK(ctx, env, "home.thread.create", map[string]any{"projectId": world.SpaceID, "id": world.ThreadID, "provider": "claude"}); err != nil {
		return scene.World{}, err
	}
	return world, nil
}

func callOK(
	ctx context.Context,
	env link.Env,
	action string,
	args map[string]any,
) (
	response client.Response,
	err error,
) {
	request, err := env.Resolver.Resolve(daemon.V1, action, args)
	if err != nil {
		return response, fmt.Errorf("seed %s: %w", action, err)
	}
	response, err = env.Caller.Do(ctx, request)
	if err != nil {
		return response, fmt.Errorf("seed %s: %w", action, err)
	}
	if response.Status < http.StatusOK || response.Status >= http.StatusMultipleChoices {
		return response, fmt.Errorf("seed %s: status %d %s: %w", action, response.Status, response.Body, ErrSeed)
	}
	return response, nil
}
