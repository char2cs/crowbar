package branchout

import "github.com/char2cs/crowbar/extensions/git/internal/branchout"

func NewDeps(ports Ports) branchout.Deps {
	return branchout.Deps{
		Threads:    threadView{threads: ports.Threads},
		Notices:    ports.Notices,
		Folders:    folderView{folders: ports.Folders},
		Allocator:  ports.Allocator,
		Keys:       ownerKeys(),
		Git:        ports.Git,
		Worktrees:  worktreeView{worktrees: ports.Worktrees},
		Operations: starter{operations: ports.Operations},
		Names:      ports.Names,
		Locks:      lockView{checker: ports.Locks},
		Chips:      chips{listing: ports.Listing, refresher: ports.Refresher},
		Logger:     ports.Logger,
	}
}
