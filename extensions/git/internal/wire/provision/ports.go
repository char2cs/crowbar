package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	intake "github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	port "github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/provision/internal/operation"
)

type Ports struct {
	Allocator    port.Allocator
	Git          port.Git
	Importer     intake.Importer
	Listing      store.Listing
	Upserts      store.Upserts
	Checkouts    checkout.Source
	ParentStarts checkout.ParentStarts
	Operations   operation.Starter
	Names        port.Names
	Logger       port.Logger
}
