package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	wiredecorate "github.com/char2cs/crowbar/extensions/git/internal/wire/decorate"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wireignore "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
	wirelock "github.com/char2cs/crowbar/extensions/git/internal/wire/lock"
)

type state struct {
	lock      *lock.Service
	decorate  *decorate.Service
	ignore    *ignore.Syncer
	refresher wirefolder.Refresher
	folder    *folder.Service
}

func newState(
	p ports,
	c core,
) state {
	locks := lock.New(wirelock.NewDeps(wirelock.Ports{
		Store:       p.lockStore,
		Badges:      p.badges,
		Actions:     p.actions,
		Constraints: p.constraints,
	}))
	decorations := decorate.New(wiredecorate.NewDeps(wiredecorate.Ports{
		Decorations: p.decorations,
		Settings:    p.settings,
		Marked:      p.marked,
	}))
	ignores := ignore.New(wireignore.NewDeps(wireignore.Ports{
		Index:       p.folderReader,
		Pusher:      p.folderReviser,
		Files:       p.files,
		Git:         c.git,
		Decorations: p.decorationTable,
	}))
	refresher := wirefolder.NewRefresher(wirefolder.Refreshing{
		Index:       p.folderReader,
		Lister:      c.worktrees,
		Statuses:    c.status,
		Decorations: decorations,
		Ignores:     ignores,
		Locks:       locks,
		Threads:     p.threadReader,
		Pulls:       c.forge.Pulls(),
	})
	return state{
		lock:      locks,
		decorate:  decorations,
		ignore:    ignores,
		refresher: refresher,
		folder: folder.New(wirefolder.NewDeps(wirefolder.Ports{
			Index:     p.folderReader,
			Upserter:  p.folderWriter,
			Remover:   p.folderWriter,
			Pusher:    p.folderReviser,
			Files:     p.files,
			Runner:    c.git,
			Lister:    c.worktrees,
			Locks:     locks,
			Refresher: refresher,
		})),
	}
}
