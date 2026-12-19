package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type parentStart struct {
	starts ParentStarts
}

func (p parentStart) ParentStart(
	repo string,
	parent provision.Parent,
) string {
	return p.starts.ParentStart(repo, parentOf(parent))
}
