package provisiongit

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type Keys struct {
	Prefix string
}

func NewKeys() Keys {
	return Keys{Prefix: RepoPrefix}
}

func (k Keys) Parse(key string) (
	owner lineage.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, k.Prefix)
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

func (k Keys) Worktree(
	root string,
	path string,
) string {
	return k.Prefix + root + WorktreeMark + path
}
