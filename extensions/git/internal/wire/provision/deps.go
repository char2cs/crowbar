package provision

import (
	setup "github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/row"
)

func NewDeps(ports Ports) setup.Deps {
	return setup.Deps{
		Allocator:    ports.Allocator,
		Git:          ports.Git,
		Importer:     ports.Importer,
		Keys:         row.OwnerKeys(),
		Listing:      row.Listing{Listing: ports.Listing},
		Logger:       ports.Logger,
		Names:        ports.Names,
		Operations:   operation.New(ports.Operations),
		ParentStarts: checkout.NewParentStart(ports.ParentStarts),
		Upserts:      row.Upserts{Listing: ports.Listing, Upserts: ports.Upserts},
		Worktrees:    checkout.NewWorktrees(ports.Checkouts),
	}
}
