package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	domainstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/exclusion"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/file"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/refusal"
)

type Ports struct {
	Index     store.Index
	Upserter  store.Upserter
	Remover   store.Remover
	Pusher    exclusion.Pusher
	Files     entry.Files
	Runner    repo.Runner
	Lister    repo.Lister
	Locks     repo.Checker
	Refresher domainstore.Refresher
	Rows      folder.Rows
}

func NewDeps(ports Ports) folder.Deps {
	return folder.Deps{
		Listing:   NewListing(ports.Index),
		Upserts:   NewUpserts(ports.Upserter),
		Removals:  store.NewRemovals(ports.Remover),
		Patterns:  exclusion.NewPatterns(ports.Pusher),
		Git:       repo.NewGit(ports.Runner, ports.Lister),
		Locks:     refusal.NewLocks(ports.Locks),
		Paths:     file.NewPaths(ports.Files),
		Files:     file.NewFiles(ports.Files),
		Refresher: ports.Refresher,
		Rows:      ports.Rows,
	}
}
