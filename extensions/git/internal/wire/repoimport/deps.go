package repoimport

import (
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	setup "github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/space"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/thread"
)

func NewDeps(ports Ports) setup.Deps {
	return setup.Deps{
		Spaces:     space.New(ports.Spaces),
		Listing:    ports.Listing,
		Upserts:    ports.Upserts,
		Allocator:  ports.Allocator,
		Icons:      ports.Icons,
		Threads:    thread.New(ports.Threads),
		Repos:      repo.Adapter{Git: ports.Git, Worktrees: ports.Worktrees},
		Branches:   ports.Branches,
		Checkouts:  ports.Checkouts,
		Forge:      ports.Forge,
		Avatars:    ports.Avatars,
		Files:      hostfs.RepoImportView(ports.Files),
		Locks:      ports.Locks,
		Rows:       ports.Rows,
		Reconciler: ports.Reconciler,
		Logger:     ports.Logger,
	}
}
