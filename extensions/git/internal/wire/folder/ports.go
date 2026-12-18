package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

type Ports struct {
	Index     Index
	Upserter  Upserter
	Remover   Remover
	Pusher    Pusher
	Files     hostfs.Files
	Runner    Runner
	Lister    Lister
	Locks     Checker
	Refresher store.Refresher
}

func NewDeps(ports Ports) folder.Deps {
	return folder.Deps{
		Listing:   NewListing(ports.Index),
		Upserts:   NewUpserts(ports.Upserter),
		Removals:  NewRemovals(ports.Remover),
		Patterns:  NewPatterns(ports.Pusher),
		Git:       NewGit(ports.Runner, ports.Lister),
		Locks:     NewLocks(ports.Locks),
		Paths:     NewPaths(ports.Files),
		Files:     NewFiles(ports.Files),
		Refresher: ports.Refresher,
	}
}
