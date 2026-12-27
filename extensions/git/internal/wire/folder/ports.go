package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/drift"
	domainstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/file"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/standing"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/refusal"
)

type Ports struct {
	Index     store.Index
	Upserter  store.Upserter
	Remover   store.Remover
	Files     entry.Files
	Runner    repo.Runner
	Lister    repo.Lister
	Locks     repo.Checker
	Refresher domainstore.Refresher
	Rows      folder.Rows
	Seen      drift.Seen
	Errands   errand.Spreader
}

func NewDeps(ports Ports) folder.Deps {
	return folder.Deps{
		Listing:   NewListing(ports.Index),
		Upserts:   NewUpserts(ports.Upserter),
		Removals:  store.NewRemovals(ports.Remover),
		Git:       repo.NewGit(ports.Runner, ports.Lister),
		Locks:     refusal.NewLocks(ports.Locks),
		Paths:     file.NewPaths(ports.Files),
		Refresher: ports.Refresher,
		Rows:      ports.Rows,
		Drift: drift.New(drift.Deps{
			Refs:    standing.NewRefs(ports.Runner),
			Indexes: standing.NewIndexes(ports.Files),
			Seen:    ports.Seen,
		}),
		Errands: ports.Errands,
	}
}
