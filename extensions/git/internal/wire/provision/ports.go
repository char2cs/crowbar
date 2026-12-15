package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type Ports struct {
	Allocator    provision.Allocator
	Git          provision.Git
	Importer     provision.Importer
	Listing      folder.Listing
	Upserts      folder.Upserts
	Checkouts    Checkouts
	ParentStarts ParentStarts
	Operations   Starter
	Names        provision.Names
	Logger       provision.Logger
}
