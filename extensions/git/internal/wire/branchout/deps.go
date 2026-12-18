package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/thread"
)

func NewDeps(ports Ports) branchout.Deps {
	return branchout.Deps{
		Threads:    thread.ThreadView{Threads: ports.Threads},
		Notices:    ports.Notices,
		Folders:    row.FolderView{Folders: ports.Folders},
		Allocator:  ports.Allocator,
		Keys:       row.OwnerKeys(),
		Git:        ports.Git,
		Worktrees:  branch.WorktreeView{Worktrees: ports.Worktrees},
		Operations: operation.Starter{Operations: ports.Operations},
		Names:      ports.Names,
		Locks:      row.LockView{Checker: ports.Locks},
		Chips:      row.Chips{Listing: ports.Listing, Refresher: ports.Refresher},
		Logger:     ports.Logger,
	}
}
