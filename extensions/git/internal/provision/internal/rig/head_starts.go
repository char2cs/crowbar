package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
)

type headStarts struct{}

func (headStarts) ParentStart(
	_ string,
	parent lineage.Parent,
) string {
	return startOf(parent)
}
