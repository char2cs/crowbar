package variant

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	spaceIDPointer     = "/id"
	spaceIDPointerV0   = "/operation/projectId"
	developSpaceEvent  = "project"
	spaceReadyDeadline = 30 * time.Second
	argName            = "name"
	argPath            = "path"
	argProjectID       = "projectId"
	argID              = "id"
	argProvider        = "provider"
	threadProvider     = "claude"
)

var ErrThreadNeedsSpace = errors.New("variant: a thread fixture needs a space fixture")

func (l Live) populate(
	ctx context.Context,
	job Job,
	session Session,
	placement Placement,
	stack *cleanups,
) (
	populated Session,
	err error,
) {
	session.Scope = NewScope(l.config.Testdata)
	seed(session.Scope, placement)
	if err = reservePorts(ctx, session.Scope, job.Scenario.Ports); err != nil {
		return Session{}, fmt.Errorf("populate: %w", err)
	}
	if session.Hosts, err = l.startHosts(ctx, job.Scenario.Given, placement.Workdir, session.Scope, stack); err != nil {
		return Session{}, fmt.Errorf("populate: %w", err)
	}
	if err = installSamples(ctx, session, job.Scenario.Given); err != nil {
		return Session{}, fmt.Errorf("populate: %w", err)
	}
	if err = registerSpaces(ctx, session, placement.Spaces); err != nil {
		return Session{}, fmt.Errorf("populate: %w", err)
	}
	if err = registerThreads(ctx, session, placement.Spaces, job.Scenario.Given); err != nil {
		return Session{}, fmt.Errorf("populate: %w", err)
	}
	return session, nil
}

func seed(
	scope *Scope,
	placement Placement,
) {
	scope.Set(scenario.Workdir(), placement.Workdir)
	for name, path := range placement.Spaces {
		scope.Set(scenario.SpacePath(name), path)
	}
	for name, path := range placement.Repos {
		scope.Set(scenario.RepoPath(name), path)
	}
}

func registerSpaces(
	ctx context.Context,
	session Session,
	spaces map[string]string,
) error {
	for _, name := range slices.Sorted(maps.Keys(spaces)) {
		call := scenario.Call{Action: ActionSpaceCreate, Args: map[string]any{argName: name, argPath: spaces[name]}}
		to := destination{capture: map[string]string{scenario.SpaceID(name): spaceIDPointerFor(session.Version)}}
		if err := callAPI(ctx, session, to, call); err != nil {
			return fmt.Errorf("register space %q: %w", name, err)
		}
		if err := awaitSpace(ctx, session); err != nil {
			return fmt.Errorf("register space %q: %w", name, err)
		}
	}
	return nil
}

func registerThreads(
	ctx context.Context,
	session Session,
	spaces map[string]string,
	declared []scenario.Fixture,
) error {
	for _, fixture := range declared {
		if fixture.Thread == "" {
			continue
		}
		if len(spaces) == 0 {
			return fmt.Errorf("register thread %q: %w", fixture.Thread, ErrThreadNeedsSpace)
		}
		space := slices.Sorted(maps.Keys(spaces))[0]
		id := uuid.NewString()
		session.Scope.Set(scenario.ThreadID(fixture.Thread), id)
		call := scenario.Call{Action: ActionThreadCreate, Args: map[string]any{
			argProjectID: "${" + scenario.SpaceID(space) + "}",
			argID:        id,
			argProvider:  threadProvider,
		}}
		if err := callAPI(ctx, session, destination{}, call); err != nil {
			return fmt.Errorf("register thread %q: %w", fixture.Thread, err)
		}
	}
	return nil
}

func awaitSpace(
	ctx context.Context,
	session Session,
) error {
	if session.Version != daemon.V0 {
		return nil
	}
	if _, err := session.Link.ReadUntil(ctx, developSpaceEvent, time.Now().Add(spaceReadyDeadline)); err != nil {
		return fmt.Errorf("await space: %w", err)
	}
	return nil
}

func spaceIDPointerFor(
	version daemon.APIVersion,
) string {
	if version == daemon.V0 {
		return spaceIDPointerV0
	}
	return spaceIDPointer
}
