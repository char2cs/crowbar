package provision

import (
	domainprovision "github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/operation"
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
		Operations:   operation.Operations{Starter: ports.Operations},
		ParentStarts: checkout.ParentStart{Starts: ports.ParentStarts},
		Upserts:      row.Upserts{Listing: ports.Listing, Upserts: ports.Upserts},
		Worktrees:    checkout.Worktrees{Checkouts: ports.Checkouts},
	}
}
