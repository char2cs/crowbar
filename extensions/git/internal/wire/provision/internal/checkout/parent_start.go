package checkout

import (
	lineage "github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type parentStart struct {
	Starts ParentStarts
}

func (p parentStart) ParentStart(
	repo string,
	parent lineage.Parent,
) string {
	return p.Starts.ParentStart(repo, parentOf(parent))
}

func NewParentStart(
	starts ParentStarts,
) lineage.ParentStarts {
	return parentStart{
		Starts: starts,
	}
}
