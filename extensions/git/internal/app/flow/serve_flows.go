package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	checkoutport "github.com/char2cs/crowbar/extensions/git/internal/checkout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire"
	wirebranchimport "github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wireprovision "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

type ServeFlows struct {
	Hosting   hosting.Service
	Checkouts checkout.Service
}

func NewServeFlows(
	p port.Set,
	c Core,
) ServeFlows {
	listing := wirefolder.NewListing(p.FolderReader)
	finder := locate.New(listing, c.Git)
	quiet := wiregit.NewGit(c.Quiet)
	rowMaker := provision.NewRowMaker(wireprovision.NewDeps(wireprovision.Ports{
		Allocator:    p.FolderReader,
		Git:          quiet,
		Listing:      listing,
		Upserts:      wirefolder.NewUpserts(p.FolderWriter),
		Checkouts:    c.Stands,
		ParentStarts: c.Stands,
		Operations:   p.Operations,
		Names:        p.Names,
		Logger:       p.Logger,
	}))
	return ServeFlows{
		Hosting: hosting.New(hosting.Deps{Finder: finder, Exec: c.Exec()}),
		Checkouts: checkout.New(checkout.Deps{
			Finder:    finder,
			Git:       c.runner,
			Defaults:  wirebranchimport.NewDefaults(quiet),
			Worktrees: c.Stands,
			Keeper:    note.NewKeeper(p.Checkouts, c.Stands),
			Book:      p.Checkouts,
			Allocator: p.FolderReader,
			Rows:      rowMaker,
			Open:      openInspector(c),
		}),
	}
}

func openInspector(c Core) checkoutport.Opener {
	return func(repository locate.Repository) (
		checkoutport.Inspector,
		error,
	) {
		return hosting.Open(c.Exec(), repository)
	}
}
