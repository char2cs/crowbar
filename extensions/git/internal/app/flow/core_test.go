package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wirelock "github.com/char2cs/crowbar/extensions/git/internal/wire/lock"
	wirerowaction "github.com/char2cs/crowbar/extensions/git/internal/wire/rowaction"

	"github.com/char2cs/crowbar/extensions/git/internal/app/double/world"
	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type stack struct {
	world *world.World
	ports port.Set
	calls *appsession.Session
	core  flow.Core
}

func newStack(t *testing.T) stack {
	t.Helper()
	w := world.New(t)
	calls := &appsession.Session{}
	calls.Enter(invocation.Call{SpaceID: world.Space})
	p := port.New(world.ImportsOver(w.Host, w.Repo))
	return stack{world: w, ports: p, calls: calls, core: flow.NewCore(p, calls)}
}

type newCoreServesTheRepositoryCase struct {
	name  string
	bound bool
}

func (tc newCoreServesTheRepositoryCase) run(t *testing.T) {
	if !tc.bound {
		t.Fatalf("%s is not built", tc.name)
	}
}

func TestNewCoreServesTheRepository(t *testing.T) {
	s := newStack(t)
	tests := []newCoreServesTheRepositoryCase{
		{name: "git", bound: s.core.Git != nil},
		{name: "worktrees", bound: s.core.Worktrees != nil},
		{name: "status", bound: s.core.Status != nil},
		{name: "diff", bound: s.core.Diff != nil},
		{name: "search", bound: s.core.Search != nil},
		{name: "sides", bound: s.core.Sides != nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
	entries, err := s.core.Worktrees.List(s.world.Repo.Dir())
	if err != nil || len(entries) != 1 {
		t.Fatalf("worktrees of the seeded repo = %+v, %v", entries, err)
	}
}

func (s stack) state() flow.State {
	deps := wirelock.NewDeps(wirelock.Ports{Store: s.ports.LockStore, Badges: s.ports.Badges, Constraints: s.ports.Constraints})
	rows := wirerowaction.New(rowaction.New(s.ports.Actions, lock.NewGate(deps), s.core.Worktrees, wirerowaction.NewSpaces(s.ports.Spaces), s.ports.Logger))
	locks := lock.New(deps, wirefolder.NewListing(s.ports.FolderReader), rows)
	return flow.NewState(s.ports.Observe(rows), s.core, locks, rows)
}
