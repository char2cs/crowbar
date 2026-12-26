package space

import (
	"fmt"
	"path/filepath"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type ownedWorktrees struct {
	folders FolderLister
	held    FolderLister
}

func NewOwnedWorktrees(
	folders FolderLister,
	held FolderLister,
) Worktrees {
	return ownedWorktrees{folders: folders, held: held}
}

func (w ownedWorktrees) Worktrees(spaceID string) (
	paths []string,
	err error,
) {
	return worktreePaths(w.folders, spaceID, func(string) bool { return true })
}

func (w ownedWorktrees) Stored(
	spaceID string,
	repo string,
) (
	paths []string,
	err error,
) {
	return worktreePaths(w.held, spaceID, func(root string) bool {
		return filepath.Clean(root) == filepath.Clean(repo)
	})
}

func worktreePaths(
	folders FolderLister,
	spaceID string,
	wanted func(root string) bool,
) (
	paths []string,
	err error,
) {
	listed, err := folders.List(spaceID)
	if err != nil {
		return nil, fmt.Errorf("space: list folders of %s: %w", spaceID, err)
	}
	for _, entry := range listed {
		owner, owned := folderowner.ParseKey(entry.Spec.Key)
		isWorktree := owned && owner.Kind != folderowner.KindRepo && wanted(owner.Root)
		if isWorktree && entry.Spec.Path != nil {
			paths = append(paths, *entry.Spec.Path)
		}
	}
	return paths, nil
}
