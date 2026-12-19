package checkout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type ParentStart struct {
	Starts ParentStarts
}

func (p ParentStart) ParentStart(
	repo string,
	parent lineage.Parent,
) string {
	return p.Starts.ParentStart(repo, parentOf(parent))
}
