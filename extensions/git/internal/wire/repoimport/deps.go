package repoimport

import (
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	domainrepoimport "github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/repo"
)

func NewDeps(ports Ports) domainrepoimport.Deps {
	return domainrepoimport.Deps{
		Spaces:     space.spaceView{Source: ports.Spaces},
		Listing:    ports.Listing,
		Upserts:    ports.Upserts,
		Allocator:  ports.Allocator,
		Icons:      ports.Icons,
		Threads:    thread.threadView{Source: ports.Threads},
		Repos:      repo.Adapter{Git: ports.Git, Worktrees: ports.Worktrees},
		Branches:   ports.Branches,
		Checkouts:  ports.Checkouts,
		Forge:      ports.Forge,
		Avatars:    ports.Avatars,
		Files:      hostfs.RepoImportView(ports.Files),
		Locks:      ports.Locks,
		Reconciler: ports.Reconciler,
		Logger:     ports.Logger,
	}
}
