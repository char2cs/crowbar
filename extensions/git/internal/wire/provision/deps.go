package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

func NewDeps(ports Ports) provision.Deps {
	return provision.Deps{
		Allocator:    ports.Allocator,
		Git:          ports.Git,
		Importer:     ports.Importer,
		Keys:         ownerKeys(),
		Listing:      listing{listing: ports.Listing},
		Logger:       ports.Logger,
		Names:        ports.Names,
		Operations:   operations{starter: ports.Operations},
		ParentStarts: parentStart{starts: ports.ParentStarts},
		Upserts:      upserts{listing: ports.Listing, upserts: ports.Upserts},
		Worktrees:    worktrees{checkouts: ports.Checkouts},
	}
}
