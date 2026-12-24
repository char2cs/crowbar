package provisiongit

import (
	"strings"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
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

func (k Keys) Placed(
	key string,
	path *string,
) (
	owner lineage.Owner,
	found bool,
) {
	owner, found = k.Parse(key)
	placed, _ := folderowner.ParsePlaced(key, record.PathText(path))
	owner.Kind, owner.Path = lineage.Kind(placed.Kind), placed.Path
	return owner, found
}

func (k Keys) Worktree(
	root string,
	path string,
) string {
	return k.Prefix + root + WorktreeMark + path
}
