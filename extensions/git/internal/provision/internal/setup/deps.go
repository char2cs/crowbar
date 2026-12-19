package setup

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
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
