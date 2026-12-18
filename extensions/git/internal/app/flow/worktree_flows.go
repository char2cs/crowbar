package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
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

type WorktreeFlows struct {
	Branchimport *branchimport.Service
	Provision    *provision.Service
	Branchout    *branchout.Service
	Integrate    *integrate.Service
}

func NewWorktreeFlows(
	p port.Ports,
	c Core,
	s State,
) WorktreeFlows {
	listing := wirefolder.NewListing(p.Folders)
	upserts := wirefolder.NewUpserts(p.Folders)
	imports := branchimport.New(wirebranchimport.NewDeps(wirebranchimport.Ports{
		Listing:    listing,
		Upserts:    upserts,
		Allocator:  p.Folders,
		Threads:    p.Threads,
		Operations: p.Operations,
		Checkouts:  c.Worktrees,
		Holders:    c.Worktrees,
		Detacher:   c.Worktrees,
		Remotes:    c.Worktrees,
		Forge:      c.forge.BranchImport(),
		Locks:      s.Lock,
		Actions:    p.Actions,
		Git:        c.Git,
		Logger:     p.Logger,
	}))
	return WorktreeFlows{
		Branchimport: imports,
		Provision: provision.New(wireprovision.NewDeps(wireprovision.Ports{
			Allocator:    p.Folders,
			Git:          c.Git,
			Importer:     imports,
			Listing:      listing,
			Upserts:      upserts,
			Checkouts:    c.Worktrees,
			ParentStarts: c.Worktrees,
			Operations:   p.Operations,
			Names:        p.Names,
			Logger:       p.Logger,
		})),
		Branchout: branchout.New(wirebranchout.NewDeps(wirebranchout.Ports{
			Threads:    p.Threads,
			Notices:    p.BranchNotices,
			Folders:    p.Folders,
			Allocator:  p.Folders,
			Git:        c.Git,
			Worktrees:  c.Worktrees,
			Operations: p.Operations,
			Names:      p.Names,
			Locks:      s.Lock,
			Listing:    listing,
			Refresher:  s.refresher,
			Logger:     p.Logger,
		})),
		Integrate: integrate.New(wireintegrate.NewDeps(wireintegrate.Ports{
			Folders:    p.Folders,
			Lister:     c.Worktrees,
			Locks:      s.Lock,
			Threads:    p.Threads,
			Operations: p.Operations,
			Merging:    c.merge,
			Git:        c.Git,
			Files:      p.Files,
			Strategies: s.Lock,
			Listing:    listing,
			Refresher:  s.refresher,
			Logger:     p.Logger,
		})),
	}
}
