package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	wiredecorate "github.com/char2cs/crowbar/extensions/git/internal/wire/decorate"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wireignore "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
	wirelock "github.com/char2cs/crowbar/extensions/git/internal/wire/lock"
)

type State struct {
	Lock      *lock.Service
	decorate  *decorate.Service
	ignore    *ignore.Syncer
	refresher wirefolder.Refresher
	Folder    *folder.Service
}

func NewState(
	p port.Ports,
	c Core,
) State {
	locks := lock.New(wirelock.NewDeps(wirelock.Ports{
		Store:       p.LockStore,
		Badges:      p.Badges,
		Actions:     p.Actions,
		Constraints: p.Constraints,
	}))
	decorations := decorate.New(wiredecorate.NewDeps(wiredecorate.Ports{
		Decorations: p.Decorations,
		Settings:    p.Settings,
		Marked:      p.Marked,
	}))
	ignores := ignore.New(wireignore.NewDeps(wireignore.Ports{
		Index:       p.Folders,
		Pusher:      p.Folders,
		Files:       p.Files,
		Git:         c.Git,
		Decorations: p.DecorationTable,
	}))
	refresher := wirefolder.NewRefresher(wirefolder.Refreshing{
		Index:       p.Folders,
		Lister:      c.Worktrees,
		Statuses:    c.Status,
		Decorations: decorations,
		Ignores:     ignores,
		Locks:       locks,
		Threads:     p.Threads,
		Pulls:       c.forge.Pulls(),
	})
	return State{
		Lock:      locks,
		decorate:  decorations,
		ignore:    ignores,
		refresher: refresher,
		Folder: folder.New(wirefolder.NewDeps(wirefolder.Ports{
			Index:     p.Folders,
			Upserter:  p.Folders,
			Remover:   p.Folders,
			Pusher:    p.Folders,
			Files:     p.Files,
			Runner:    c.Git,
			Lister:    c.Worktrees,
			Locks:     locks,
			Refresher: refresher,
		})),
	}
}
