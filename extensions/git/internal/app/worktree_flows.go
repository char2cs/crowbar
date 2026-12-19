package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wirebranchimport "github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport"
	wirebranchout "github.com/char2cs/crowbar/extensions/git/internal/wire/branchout"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wireintegrate "github.com/char2cs/crowbar/extensions/git/internal/wire/integrate"
	wireprovision "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

type worktreeFlows struct {
	branchimport *branchimport.Service
	provision    *provision.Service
	branchout    *branchout.Service
	integrate    *integrate.Service
}

func newWorktreeFlows(
	p ports,
	c core,
	s state,
) worktreeFlows {
	listing := wirefolder.NewListing(p.folderReader)
	upserts := wirefolder.NewUpserts(p.folderWriter)
	imports := branchimport.New(wirebranchimport.NewDeps(wirebranchimport.Ports{
		Listing:    listing,
		Upserts:    upserts,
		Allocator:  p.folderReader,
		Threads:    p.threadWriter,
		Operations: p.operations,
		Checkouts:  c.worktrees,
		Holders:    c.worktrees,
		Detacher:   c.worktrees,
		Remotes:    c.worktrees,
		Forge:      c.forge.BranchImport(),
		Locks:      s.lock,
		Actions:    p.actions,
		Git:        c.git,
		Logger:     p.logger,
	}))
	return worktreeFlows{
		branchimport: imports,
		provision: provision.New(wireprovision.NewDeps(wireprovision.Ports{
			Allocator:    p.folderReader,
			Git:          c.git,
			Importer:     imports,
			Listing:      listing,
			Upserts:      upserts,
			Checkouts:    c.worktrees,
			ParentStarts: c.worktrees,
			Operations:   p.operations,
			Names:        p.names,
			Logger:       p.logger,
		})),
		branchout: branchout.New(wirebranchout.NewDeps(wirebranchout.Ports{
			Threads:    p.threadRelocator,
			Notices:    p.branchNotices,
			Folders:    p.folderEditor,
			Allocator:  p.folderReader,
			Git:        c.git,
			Worktrees:  c.worktrees,
			Operations: p.operations,
			Names:      p.names,
			Locks:      s.lock,
			Listing:    listing,
			Refresher:  s.refresher,
			Logger:     p.logger,
		})),
		integrate: integrate.New(wireintegrate.NewDeps(wireintegrate.Ports{
			Folders:    p.folderMover,
			Lister:     c.worktrees,
			Locks:      s.lock,
			Threads:    p.threadReader,
			Operations: p.operations,
			Merging:    c.merge,
			Git:        c.git,
			Files:      p.files,
			Strategies: s.lock,
			Listing:    listing,
			Refresher:  s.refresher,
			Logger:     p.logger,
		})),
	}
}
