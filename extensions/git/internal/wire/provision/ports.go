package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type Ports struct {
	Allocator    provision.Allocator
	Git          provision.Git
	Importer     provision.Importer
	Listing      store.Listing
	Upserts      store.Upserts
	Checkouts    Checkouts
	ParentStarts ParentStarts
	Operations   Starter
	Names        provision.Names
	Logger       provision.Logger
}
