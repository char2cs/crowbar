package branchimport

import "github.com/char2cs/crowbar/extensions/git/internal/branchimport"

func NewDeps(ports Ports) branchimport.Deps {
	return branchimport.Deps{
		Listing:    ports.Listing,
		Upserts:    ports.Upserts,
		Allocator:  ports.Allocator,
		Threads:    threadCreator{threads: ports.Threads},
		Operations: operations{starter: ports.Operations},
		Checkouts:  ports.Checkouts,
		Holders:    ports.Holders,
		Tips:       tips{git: ports.Git},
		Detacher:   ports.Detacher,
		Remotes:    ports.Remotes,
		Forge:      ports.Forge,
		Defaults:   defaults{git: ports.Git},
		Locks:      ports.Locks,
		Actions:    ports.Actions,
		Logger:     ports.Logger,
	}
}
