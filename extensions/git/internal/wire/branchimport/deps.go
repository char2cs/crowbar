package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/thread"
)

func NewDeps(ports Ports) branchimport.Deps {
	return branchimport.Deps{
		Listing:    ports.Listing,
		Upserts:    ports.Upserts,
		Allocator:  ports.Allocator,
		Threads:    thread.ThreadCreator{Threads: ports.Threads},
		Operations: operation.Operations{Starter: ports.Operations},
		Checkouts:  ports.Checkouts,
		Holders:    ports.Holders,
		Tips:       branch.Tips{Git: ports.Git},
		Detacher:   ports.Detacher,
		Remotes:    ports.Remotes,
		Forge:      ports.Forge,
		Defaults:   defaults{git: ports.Git},
		Locks:      ports.Locks,
		Actions:    ports.Actions,
		Logger:     ports.Logger,
	}
}
