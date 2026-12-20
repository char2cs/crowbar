package rig

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
)

type TestKeys struct{}

func (TestKeys) Parse(key string) (
	owner lineage.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, RepoPrefix)
	if !found {
		return lineage.Owner{}, false
	}
	if root, path, split := strings.Cut(rest, WorktreeMark); split {
		return lineage.Owner{Kind: lineage.KindWorktree, Root: root, Path: path}, true
	}
	if root, branch, split := strings.Cut(rest, BranchMark); split {
		return lineage.Owner{Kind: lineage.KindPlaceholder, Root: root, Branch: branch}, true
	}
	return lineage.Owner{Kind: lineage.KindRepo, Root: rest}, true
}

func (TestKeys) Worktree(
	root string,
	path string,
) string {
	return RepoPrefix + root + WorktreeMark + path
}
