package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	wirebranchimport "github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport"
	wirediscard "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wiremigrate "github.com/char2cs/crowbar/extensions/git/internal/wire/migrate"
	wirerepoimport "github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport"
	wirereview "github.com/char2cs/crowbar/extensions/git/internal/wire/review"
	wireschedule "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
)

type recordFlows struct {
	review     *review.Service
	discard    *discard.Service
	repoimport *repoimport.Service
	schedule   *schedule.Service
	migrate    *migrate.Service
}

func newRecordFlows(
	p ports,
	c core,
	s state,
) recordFlows {
	return recordFlows{
		review: review.New(wirereview.NewDeps(wirereview.Ports{
			Reader:  p.reviewReader,
			Writer:  p.reviewWriter,
			Events:  p.events,
			Calls:   p.waits,
			Avatars: c.forge.ReviewAvatars(),
			Clock:   p.clock,
			Names:   p.names,
		})),
		discard: discard.New(wirediscard.NewDeps(wirediscard.Ports{
			Folders:    p.folderEditor,
			Locks:      s.lock,
			Worktrees:  c.removals,
			Threads:    p.threadEditor,
			Checkouts:  c.removals,
			Roots:      c.removable,
			Merge:      c.merge,
			Defaults:   wirebranchimport.NewDefaults(c.git),
			Operations: p.operations,
			Git:        c.git,
			Logger:     p.logger,
		})),
		repoimport: repoimport.New(wirerepoimport.NewDeps(wirerepoimport.Ports{
			Spaces:     p.spaces,
			Listing:    wirefolder.NewListing(p.folderReader),
			Upserts:    wirefolder.NewUpserts(p.folderWriter),
			Allocator:  p.folderReader,
			Icons:      p.folderWriter,
			Threads:    p.threadEditor,
			Git:        c.git,
			Worktrees:  c.worktrees,
			Branches:   c.worktrees,
			Checkouts:  c.worktrees,
			Forge:      c.forge.RepoImport(),
			Avatars:    c.forge.RepoAvatars(),
			Files:      p.files,
			Locks:      s.lock,
			Reconciler: s.folder,
			Logger:     p.logger,
		})),
		schedule: schedule.New(wireschedule.NewDeps(wireschedule.Ports{
			Folders:     p.folderMover,
			Lister:      c.worktrees,
			Locks:       s.lock,
			Threads:     p.threadReader,
			Forge:       c.forge.Schedule(),
			Runner:      c.runner,
			Statuses:    c.status,
			Decorating:  s.decorate,
			Decorations: p.scheduleDecor,
			Marked:      p.marked,
			Storage:     p.scheduleStore,
			Logger:      p.logger,
		})),
		migrate: migrate.New(wiremigrate.NewDeps(wiremigrate.Ports{
			Handoff:   p.handoff,
			Store:     p.migrateStore,
			Threads:   p.threadRelocator,
			Allocator: p.folderReader,
			Notices:   p.migrateNotices,
		})),
	}
}
