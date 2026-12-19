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
	integrate    integrate.Integrator
}

func newWorktreeFlows(
	p ports,
	c core,
	s state,
) worktreeFlows {
	listing := wirefolder.NewListing(p.folders)
	upserts := wirefolder.NewUpserts(p.folders)
	imports := branchimport.New(wirebranchimport.NewDeps(wirebranchimport.Ports{
		Listing:    listing,
		Upserts:    upserts,
		Allocator:  p.folders,
		Threads:    p.threads,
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
			Allocator:    p.folders,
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
			Threads:    p.threads,
			Notices:    p.branchNotices,
			Folders:    p.folders,
			Allocator:  p.folders,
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
			Folders:    p.folders,
			Lister:     c.worktrees,
			Locks:      s.lock,
			Threads:    p.threads,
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
