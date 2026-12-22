package space

import (
	"fmt"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type ownedWorktrees struct {
	folders FolderLister
}

func NewOwnedWorktrees(folders FolderLister) Worktrees {
	return ownedWorktrees{folders: folders}
}

func (w ownedWorktrees) Worktrees(spaceID string) (
	paths []string,
	err error,
) {
	listed, err := w.folders.List(spaceID)
	if err != nil {
		return nil, fmt.Errorf("space: list folders of %s: %w", spaceID, err)
	}
	for _, entry := range listed {
		owner, owned := folderowner.ParseKey(entry.Spec.Key)
		isWorktree := owned && owner.Kind == folderowner.KindWorktree
		if isWorktree && entry.Spec.Path != nil {
			paths = append(paths, *entry.Spec.Path)
		}
	}
	return paths, nil
}
