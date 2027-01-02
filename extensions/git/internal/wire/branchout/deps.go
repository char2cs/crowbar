package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/origin"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/pending"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/refusal"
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
		Origins:    origin.New(ports.Listing, ports.Defaults, ports.Starts),
		Changes:    pending.New(ports.Git, ports.Status),
		Operations: operation.New(ports.Operations),
		Names:      ports.Names,
		Locks:      refusal.NewLocks(ports.Locks),
		Chips:      row.Chips{Listing: ports.Listing, Refresher: ports.Refresher},
		Logger:     ports.Logger,
	}
}
