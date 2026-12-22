package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Deps struct {
	Listing   store.Listing
	Upserts   store.Upserts
	Removals  store.Removals
	Patterns  guard.Patterns
	Git       repo.Git
	Locks     guard.Locks
	Paths     repo.Paths
	Files     repo.Files
	Refresher store.Refresher
	Rows      Rows
}
