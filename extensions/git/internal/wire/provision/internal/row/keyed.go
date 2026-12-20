package row

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	lineage "github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type keyed struct {
	parse    func(key string) (owner lineage.Owner, found bool)
	worktree func(root string, path string) string
}

func OwnerKeys() Keys {
	return keyed{parse: ownerOf, worktree: domainowner.WorktreeKey}
}

func (k keyed) Parse(key string) (
	owner lineage.Owner,
	found bool,
) {
	return k.parse(key)
}

func (k keyed) Worktree(
	root string,
	path string,
) string {
	return k.worktree(root, path)
}

func ownerOf(key string) (
	owner lineage.Owner,
	found bool,
) {
	parsed, found := domainowner.ParseKey(key)
	if !found {
		return lineage.Owner{}, false
	}
	return lineage.Owner{
		Kind:   lineage.Kind(parsed.Kind),
		Root:   parsed.Root,
		Path:   parsed.Path,
		Branch: parsed.Branch,
	}, true
}
