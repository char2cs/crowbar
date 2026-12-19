package row

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type keys struct {
	parse    func(key string) (owner provision.Owner, found bool)
	worktree func(root string, path string) string
}

func OwnerKeys() provision.Keys {
	return keys{parse: ownerOf, worktree: domainowner.WorktreeKey}
}

func (k keys) Parse(key string) (
	owner provision.Owner,
	found bool,
) {
	return k.parse(key)
}

func (k keys) Worktree(
	root string,
	path string,
) string {
	return k.worktree(root, path)
}

func ownerOf(key string) (
	owner provision.Owner,
	found bool,
) {
	parsed, found := domainowner.ParseKey(key)
	if !found {
		return provision.Owner{}, false
	}
	return provision.Owner{
		Kind:   provision.Kind(parsed.Kind),
		Root:   parsed.Root,
		Path:   parsed.Path,
		Branch: parsed.Branch,
	}, true
}
