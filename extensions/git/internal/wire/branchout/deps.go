package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
)

func NewDeps(ports Ports) branchout.Deps {
	return branchout.Deps{
		Threads:    thread.threadView{Threads: ports.Threads},
		Notices:    ports.Notices,
		Folders:    row.folderView{Folders: ports.Folders},
		Allocator:  ports.Allocator,
		Keys:       row.OwnerKeys(),
		Git:        ports.Git,
		Worktrees:  branch.worktreeView{Worktrees: ports.Worktrees},
		Operations: operation.starter{Operations: ports.Operations},
		Names:      ports.Names,
		Locks:      row.LockView{Checker: ports.Locks},
		Chips:      row.Chips{Listing: ports.Listing, Refresher: ports.Refresher},
		Logger:     ports.Logger,
	}
}
