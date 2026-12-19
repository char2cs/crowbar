package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/operation"
)

type Ports struct {
	Allocator    provision.Allocator
	Git          provision.Git
	Importer     provision.Importer
	Listing      store.Listing
	Upserts      store.Upserts
	Checkouts    checkout.Checkouts
	ParentStarts checkout.ParentStarts
	Operations   operation.Starter
	Names        provision.Names
	Logger       provision.Logger
}
