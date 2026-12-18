package migrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type keys struct {
	root     func(key string) (root string, found bool)
	worktree func(root string, path string) string
}

func ownerKeys() keys {
	return keys{root: rootOf, worktree: owner.WorktreeKey}
}

func (k keys) Root(key string) (
	root string,
	found bool,
) {
	return k.root(key)
}

func (k keys) Worktree(
	root string,
	path string,
) string {
	return k.worktree(root, path)
}

func rootOf(key string) (
	root string,
	found bool,
) {
	owner, found := owner.ParseKey(key)
	return owner.Root, found
}
