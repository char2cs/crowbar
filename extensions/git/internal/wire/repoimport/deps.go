package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/view"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

func NewDeps(ports Ports) repoimport.Deps {
	return repoimport.Deps{
		Spaces:     spaceView{source: ports.Spaces},
		Listing:    ports.Listing,
		Upserts:    ports.Upserts,
		Allocator:  ports.Allocator,
		Icons:      ports.Icons,
		Threads:    threadView{source: ports.Threads},
		Repos:      repos{git: ports.Git, worktrees: ports.Worktrees},
		Branches:   ports.Branches,
		Checkouts:  ports.Checkouts,
		Forge:      ports.Forge,
		Avatars:    ports.Avatars,
		Files:      view.RepoImport(ports.Files),
		Locks:      ports.Locks,
		Reconciler: ports.Reconciler,
		Logger:     ports.Logger,
	}
}
