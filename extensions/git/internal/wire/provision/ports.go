package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
)

type Ports struct {
	Allocator    port.Allocator
	Git          port.Git
	Importer     intake.Importer
	Listing      folder.Listing
	Upserts      folder.Upserts
	Checkouts    Checkouts
	ParentStarts ParentStarts
	Operations   Starter
	Names        port.Names
	Logger       port.Logger
}
