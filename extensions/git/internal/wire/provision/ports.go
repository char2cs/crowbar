package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	domainprovision "github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/operation"
)

type Ports struct {
	Allocator    domainprovision.Allocator
	Git          domainprovision.Git
	Importer     domainprovision.Importer
	Listing      store.Listing
	Upserts      store.Upserts
	Checkouts    checkout.Checkouts
	ParentStarts checkout.ParentStarts
	Operations   operation.Starter
	Names        domainprovision.Names
	Logger       domainprovision.Logger
}
