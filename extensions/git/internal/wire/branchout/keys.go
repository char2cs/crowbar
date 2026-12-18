package branchout

import (
	branchoutowner "github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type keys struct {
	parse    func(key string) (owner branchoutowner.Owner, found bool)
	worktree func(root string, path string) string
}

func ownerKeys() keys {
	return keys{parse: ownerOf, worktree: folderowner.WorktreeKey}
}

func (k keys) Parse(key string) (
	owner branchoutowner.Owner,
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
	owner branchoutowner.Owner,
	found bool,
) {
	parsed, found := folderowner.ParseKey(key)
	if !found {
		return branchoutowner.Owner{}, false
	}
	return branchoutowner.Owner{Kind: branchoutowner.Kind(parsed.Kind), Root: parsed.Root, Path: parsed.Path}, true
}
