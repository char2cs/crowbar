package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	wiredecorate "github.com/char2cs/crowbar/extensions/git/internal/wire/decorate"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	refresh "github.com/char2cs/crowbar/extensions/git/internal/wire/folder/refresh"
	wireignore "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/refusal"
	wirerowaction "github.com/char2cs/crowbar/extensions/git/internal/wire/rowaction"
)

type State struct {
	Lock      lock.Service
	Rows      wirerowaction.Bridge
	decorate  decorate.Service
	ignore    ignore.Syncer
	refresher wirefolder.Refresher
	Folder    folder.Service
}

func NewState(
	p port.Set,
	c Core,
	locks lock.Service,
	rows wirerowaction.Bridge,
) State {
	decorations := decorate.New(wiredecorate.NewDeps(wiredecorate.Ports{
		Decorations: p.Decorations,
		Settings:    p.Settings,
		Marked:      p.Marked,
	}))
	ignores := ignore.New(wireignore.NewDeps(wireignore.Ports{
		Index:       p.FolderReader,
		Pusher:      p.FolderReviser,
		Files:       p.Files,
		Git:         c.Git,
		Decorations: p.DecorationTable,
	}))
	refresher := wirefolder.NewRefresher(refresh.Refresh{
		Index:       p.FolderReader,
		Lister:      c.Worktrees,
		Statuses:    c.Status,
		Decorations: decorations,
		Ignores:     ignores,
		Locks:       locks,
		Guard:       refusal.NewLocks(locks),
		Threads:     p.ThreadReader,
		Pulls:       p.Pulls,
	}, p.Events)
	return State{
		Lock:      locks,
		Rows:      rows,
		decorate:  decorations,
		ignore:    ignores,
		refresher: refresher,
		Folder: folder.New(wirefolder.NewDeps(wirefolder.Ports{
			Index:     p.FolderReader,
			Upserter:  p.FolderWriter,
			Remover:   p.FolderWriter,
			Files:     p.Files,
			Runner:    c.Git,
			Lister:    c.Worktrees,
			Locks:     locks,
			Refresher: refresher,
			Rows:      rows,
			Seen:      p.Seen,
			Errands:   p.Errands,
		})),
	}
}
