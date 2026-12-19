package setup

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
)

type Deps struct {
	Git          port.Git
	Worktrees    lineage.Worktrees
	ParentStarts lineage.ParentStarts
	Keys         lineage.Keys
	Listing      spec.Listing
	Upserts      spec.Upserts
	Allocator    port.Allocator
	Operations   port.Operations
	Importer     intake.Importer
	Names        port.Names
	Logger       port.Logger
}
