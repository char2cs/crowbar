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
	Git       repo.Git
	Locks     guard.Locks
	Paths     guard.Paths
	Refresher store.Refresher
	Rows      Rows
}
