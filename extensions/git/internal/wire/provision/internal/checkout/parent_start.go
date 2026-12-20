package checkout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type parentStart struct {
	Starts ParentStarts
}

func (p parentStart) ParentStart(
	repo string,
	parent provision.Parent,
) string {
	return p.Starts.ParentStart(repo, parentOf(parent))
}
