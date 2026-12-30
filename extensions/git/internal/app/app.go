package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wirelock "github.com/char2cs/crowbar/extensions/git/internal/wire/lock"
	wirerowaction "github.com/char2cs/crowbar/extensions/git/internal/wire/rowaction"
	"github.com/char2cs/crowbar/extensions/guest"
)

func Build(imports host.Imports) (
	routes guest.Routes,
	err error,
) {
	calls := appsession.New()
	p := port.New(imports)
	c := flow.NewCore(p, calls)
	calls.OnEnter(c.Forget)
	c.Listings.OnMove(c.ForgetPlaces)
	lockDeps := wirelock.NewDeps(wirelock.Ports{
		Store:       p.LockStore,
		Badges:      p.Badges,
		Constraints: p.Constraints,
	})
	offering := rowaction.New(p.Actions, lock.NewGate(lockDeps), c.Worktrees, wirerowaction.NewSpaces(p.Spaces), p.Logger)
	rows := wirerowaction.New(offering)
	locks := lock.New(lockDeps, wirefolder.NewListing(p.FolderReader), rows)
	p = p.Observe(rows)
	p = p.WithFolders(
		c.Listings.Watch(p.FolderReader),
		c.Listings.WatchWriter(p.FolderWriter),
		c.Listings.WatchReviser(p.FolderReviser),
	)
	s := flow.NewState(p, c, locks, rows)
	w := flow.NewWorktreeFlows(p, c, s)
	r := flow.NewRecordFlows(p, c, s, calls)
	q := flow.NewQueryFlows(p, c, s, calls, w, r)
	v := flow.NewServeFlows(p, c)
	return assemble(calls, c, s, w, r, q, c.ToolCheck(p.ToolFacts), p.Logger.Warn, p.BranchNotices.Replay, v.Hosting.Serves(), v.Checkouts.Serves())
}
