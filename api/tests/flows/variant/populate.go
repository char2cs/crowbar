package variant

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	spaceIDPointer     = "/projectId"
	spaceIDPointerV0   = "/operation/projectId"
	developSpaceEvent  = "project"
	spaceReadyDeadline = 30 * time.Second
	argName            = "name"
	argPath            = "path"
)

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
	if err = registerSpaces(ctx, session, placement.Spaces); err != nil {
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

func awaitSpace(
	ctx context.Context,
	session Session,
) error {
	if session.Version != engine.V0 {
		return nil
	}
	if _, err := session.Link.ReadUntil(ctx, developSpaceEvent, time.Now().Add(spaceReadyDeadline)); err != nil {
		return fmt.Errorf("await space: %w", err)
	}
	return nil
}

func spaceIDPointerFor(
	version engine.APIVersion,
) string {
	if version == engine.V0 {
		return spaceIDPointerV0
	}
	return spaceIDPointer
}
