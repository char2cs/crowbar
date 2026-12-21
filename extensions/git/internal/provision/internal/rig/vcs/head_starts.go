package vcs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type HeadStarts func(parent lineage.Parent) string

func NewHeadStarts() HeadStarts {
	return startOf
}

func (h HeadStarts) ParentStart(
	_ string,
	parent lineage.Parent,
) string {
	return h(parent)
}
