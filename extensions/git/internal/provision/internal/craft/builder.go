package craft

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

type Builder interface {
	Build(
		operation port.Operation,
		attempt trial.Attempt,
	) error
	BranchAt(dir string) (
		branch string,
		err error,
	)
	ParentAt(dir string) (
		parent lineage.Parent,
		err error,
	)
}
