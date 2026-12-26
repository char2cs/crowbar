package row

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	lineage "github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type keyed struct {
	parse    func(key string) (owner lineage.Owner, found bool)
	worktree func(root, path string) string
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

func (k keyed) Placed(
	key string,
	path *string,
) (
	owner lineage.Owner,
	found bool,
) {
	parsed, found := domainowner.ParsePlaced(key, record.PathText(path))
	return lineageOf(parsed), found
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
	return lineageOf(parsed), true
}

func lineageOf(parsed domainowner.Owner) lineage.Owner {
	return lineage.Owner{
		Kind:   lineage.Kind(parsed.Kind),
		Root:   parsed.Root,
		Path:   parsed.Path,
		Branch: parsed.Branch,
	}
}
