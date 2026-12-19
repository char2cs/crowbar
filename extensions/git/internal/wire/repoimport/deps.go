package repoimport

import (
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	domainrepoimport "github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/space"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/thread"
)

func NewDeps(ports Ports) domainrepoimport.Deps {
	return domainrepoimport.Deps{
		Spaces:     space.SpaceView{Source: ports.Spaces},
		Listing:    ports.Listing,
		Upserts:    ports.Upserts,
		Allocator:  ports.Allocator,
		Icons:      ports.Icons,
		Threads:    thread.ThreadView{Source: ports.Threads},
		Repos:      repo.Repos{Git: ports.Git, Worktrees: ports.Worktrees},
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
