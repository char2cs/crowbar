package vcs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type HeadStarts struct{}

func (HeadStarts) ParentStart(
	_ string,
	parent lineage.Parent,
) string {
	return startOf(parent)
}
