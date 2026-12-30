package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space/ancestry"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	wirebranchimport "github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport"
	wirediscard "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wiremigrate "github.com/char2cs/crowbar/extensions/git/internal/wire/migrate"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/refusal"
	wirerepoimport "github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport"
	wirereview "github.com/char2cs/crowbar/extensions/git/internal/wire/review"
	wireschedule "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
)

type RecordFlows struct {
	Review     review.Service
	Listing    placement.Lister
	History    placement.Lister
	Discard    discard.Service
	Repoimport repoimport.Service
	Schedule   schedule.Service
	Migrate    migrate.Migrator
}

func NewRecordFlows(
	p port.Set,
	c Core,
	s State,
	calls appsession.Session,
) RecordFlows {
	folders := ancestry.NewChangeFolders(p.FolderReader, c.Worktrees, refusal.NewLocks(s.Lock))
	refs := ancestry.NewBaseRefs(calls, folders, c.Status)
	files := wirereview.NewFiles(calls, refs, c.Sides)
	reviews := review.New(wirereview.NewDeps(wirereview.Ports{
		Reader:  p.ReviewReader,
		Writer:  p.ReviewWriter,
		Events:  p.Events,
		Calls:   p.Waits,
		Avatars: c.forge.ReviewAvatars(),
		Clock:   p.Clock,
		Names:   p.Names,
		Files:   files,
	}))
	return RecordFlows{
		Review:  reviews,
		Listing: placement.NewListing(reviews, files),
		History: placement.NewHistory(reviews, files),
		Discard: discard.New(wirediscard.NewDeps(wirediscard.Ports{
			Folders:    p.FolderEditor,
			Locks:      s.Lock,
			Worktrees:  c.removals,
			Threads:    p.ThreadEditor,
			Checkouts:  c.removals,
			Roots:      c.removable,
			Merge:      c.merge,
			Defaults:   wirebranchimport.NewDefaults(c.Git),
			Operations: p.Operations,
			Git:        c.Git,
			Logger:     p.Logger,
			Notes:      note.NewKeeper(p.Checkouts, c.Stands),
		})),
		Repoimport: repoimport.New(wirerepoimport.NewDeps(wirerepoimport.Ports{
			Spaces:     p.Spaces,
			Listing:    wirefolder.NewListing(p.FolderReader),
			Upserts:    wirefolder.NewUpserts(p.FolderWriter),
			Allocator:  p.FolderReader,
			Icons:      p.FolderWriter,
			Threads:    p.ThreadEditor,
			Git:        c.Git,
			Worktrees:  c.Worktrees,
			Branches:   c.Worktrees,
			Checkouts:  c.Worktrees,
			Forge:      c.forge.RepoImport(),
			Avatars:    c.forge.RepoAvatars(),
			Files:      p.Files,
			Locks:      s.Lock,
			Rows:       s.Rows,
			Reconciler: s.Folder,
			Logger:     p.Logger,
		})),
		Schedule: schedule.New(wireschedule.NewDeps(wireschedule.Ports{
			Folders:     p.FolderMover,
			Lister:      c.Worktrees,
			Locks:       s.Lock,
			Threads:     p.ThreadReader,
			Forge:       c.forge.Schedule(),
			Pulls:       p.Pulls,
			Runner:      c.runner,
			Decorations: p.ScheduleDecor,
			Marked:      p.Marked,
			Storage:     p.ScheduleStore,
			Errands:     p.Errands,
			Logger:      p.Logger,
		})),
		Migrate: migrate.New(wiremigrate.NewDeps(wiremigrate.Ports{
			Handoff:   p.Handoff,
			Store:     p.MigrateStore,
			Threads:   p.ThreadRelocator,
			Allocator: p.FolderReader,
			Notices:   p.MigrateNotices,
		})),
	}
}
