package live

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/variant/bundled"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/request"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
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
	job verdict.Job,
	session stage.Session,
	placement bundled.Placement,
	app sandbox.Home,
	stack *Cleanups,
) (
	populated stage.Session,
	err error,
) {
	session.Scope = ledger.NewScope(l.config.Testdata)
	seed(session.Scope, placement)
	if err = ledger.ReservePorts(ctx, session.Scope, job.Scenario.Ports); err != nil {
		return stage.Session{}, fmt.Errorf("populate: %w", err)
	}
	if session.Hosts, err = l.startHosts(ctx, job.Scenario.Given, placement.Workdir, app, session.Scope, stack); err != nil {
		return stage.Session{}, fmt.Errorf("populate: %w", err)
	}
	if err = bundled.InstallSamples(ctx, session, job.Scenario.Given); err != nil {
		return stage.Session{}, fmt.Errorf("populate: %w", err)
	}
	if err = registerSpaces(ctx, session, placement.Spaces); err != nil {
		return stage.Session{}, fmt.Errorf("populate: %w", err)
	}
	if err = registerThreads(ctx, session, placement.Spaces, job.Scenario.Given); err != nil {
		return stage.Session{}, fmt.Errorf("populate: %w", err)
	}
	return session, nil
}

func seed(
	scope *ledger.Scope,
	placement bundled.Placement,
) {
	scope.Set(arrange.Workdir(), placement.Workdir)
	for name, path := range placement.Spaces {
		scope.Set(arrange.SpacePath(name), path)
	}
	for name, path := range placement.Repos {
		scope.Set(arrange.RepoPath(name), path)
	}
}

func registerSpaces(
	ctx context.Context,
	session stage.Session,
	spaces map[string]string,
) error {
	for _, name := range slices.Sorted(maps.Keys(spaces)) {
		call := invoke.Call{Action: refuse.ActionSpaceCreate, Args: map[string]any{argName: name, argPath: spaces[name]}}
		to := request.Destination{Capture: map[string]string{arrange.SpaceID(name): spaceIDPointerFor(session.Version)}}
		if err := request.CallAPI(ctx, session, to, call); err != nil {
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
	session stage.Session,
	spaces map[string]string,
	declared []arrange.Fixture,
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
		session.Scope.Set(arrange.ThreadID(fixture.Thread), id)
		call := invoke.Call{Action: refuse.ActionThreadCreate, Args: map[string]any{
			argProjectID: "${" + arrange.SpaceID(space) + "}",
			argID:        id,
			argProvider:  threadProvider,
		}}
		if err := request.CallAPI(ctx, session, request.Destination{}, call); err != nil {
			return fmt.Errorf("register thread %q: %w", fixture.Thread, err)
		}
	}
	return nil
}

func awaitSpace(
	ctx context.Context,
	session stage.Session,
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
