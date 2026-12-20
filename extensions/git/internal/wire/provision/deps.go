package provision

import (
	domainprovision "github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/row"
)

func NewDeps(ports Ports) domainprovision.Deps {
	return domainprovision.Deps{
		Allocator:    ports.Allocator,
		Git:          ports.Git,
		Importer:     ports.Importer,
		Keys:         row.OwnerKeys(),
		Listing:      row.Listing{Listing: ports.Listing},
		Logger:       ports.Logger,
		Names:        ports.Names,
		Operations:   operation.adapter{Starter: ports.Operations},
		ParentStarts: checkout.parentStart{Starts: ports.ParentStarts},
		Upserts:      row.Upserts{Listing: ports.Listing, Upserts: ports.Upserts},
		Worktrees:    checkout.worktrees{Checkouts: ports.Checkouts},
	}
}
