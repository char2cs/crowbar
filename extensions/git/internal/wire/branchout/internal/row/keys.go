package row

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	domainownerx "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
)

type keys struct {
	parse    func(key string) (owner domainowner.Owner, found bool)
	worktree func(root, path string) string
}

func OwnerKeys() domainowner.Keys {
	return keys{parse: ownerOf, worktree: domainownerx.WorktreeKey}
}

func (k keys) Parse(key string) (
	owner domainowner.Owner,
	found bool,
) {
	return k.parse(key)
}

func (k keys) Placed(
	key string,
	path *string,
) (
	owner domainowner.Owner,
	found bool,
) {
	parsed, found := domainownerx.ParsePlaced(key, record.PathText(path))
	return branchoutOf(parsed), found
}

func (k keys) Worktree(
	root string,
	path string,
) string {
	return k.worktree(root, path)
}

func ownerOf(key string) (
	owner domainowner.Owner,
	found bool,
) {
	parsed, found := domainownerx.ParseKey(key)
	if !found {
		return domainowner.Owner{}, false
	}
	return branchoutOf(parsed), true
}

func branchoutOf(parsed domainownerx.Owner) domainowner.Owner {
	return domainowner.Owner{Kind: domainowner.Kind(parsed.Kind), Root: parsed.Root, Path: parsed.Path}
}
