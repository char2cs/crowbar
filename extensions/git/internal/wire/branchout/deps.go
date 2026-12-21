package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/thread"
)

func NewDeps(ports Ports) branchout.Deps {
	return branchout.Deps{
		Threads:    thread.New(ports.Threads),
		Notices:    ports.Notices,
		Folders:    row.New(ports.Folders),
		Allocator:  ports.Allocator,
		Keys:       row.OwnerKeys(),
		Git:        ports.Git,
		Worktrees:  branch.New(ports.Worktrees),
		Operations: operation.New(ports.Operations),
		Names:      ports.Names,
		Locks:      wire.NewLocks(ports.Locks),
		Chips:      row.Chips{Listing: ports.Listing, Refresher: ports.Refresher},
		Logger:     ports.Logger,
	}
}
