package ancestry

import (
	"fmt"
	"slices"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	changefolder "github.com/char2cs/crowbar/extensions/git/internal/change/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/guard"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type worktreeFolders struct {
	folders   FolderLister
	worktrees *worktree.Service
	locks     guard.Locks
}

func NewChangeFolders(
	folders FolderLister,
	worktrees *worktree.Service,
	locks guard.Locks,
) ChangeFolders {
	return worktreeFolders{folders: folders, worktrees: worktrees, locks: locks}
}

func (f worktreeFolders) Find(
	space string,
	key string,
) (
	found changefolder.Folder,
	ok bool,
	err error,
) {
	listed, err := f.folders.List(space)
	if err != nil {
		return changefolder.Folder{}, false, fmt.Errorf("app: list folders of %s: %w", space, err)
	}
	return f.viewOf(listed, key)
}

func (f worktreeFolders) OwnedParent(
	space string,
	key string,
) (
	parent changefolder.Folder,
	ok bool,
	err error,
) {
	listed, err := f.folders.List(space)
	if err != nil {
		return changefolder.Folder{}, false, fmt.Errorf("app: list folders of %s: %w", space, err)
	}
	for _, ancestor := range ancestorsOf(listed, key) {
		if _, owned := folderowner.ParseKey(ancestor); owned {
			return f.viewOf(listed, ancestor)
		}
	}
	return changefolder.Folder{}, false, nil
}

func (f worktreeFolders) viewOf(
	listed []spec.Folder,
	key string,
) (
	view changefolder.Folder,
	ok bool,
	err error,
) {
	index := slices.IndexFunc(listed, func(candidate spec.Folder) bool {
		return candidate.Spec.Key == key
	})
	if index < 0 {
		return changefolder.Folder{}, false, nil
	}
	item := listed[index].Spec
	view = changefolder.Folder{Key: key, Merging: item.State.Phase == spec.PhaseBusy}
	if item.Path != nil {
		view.Path = *item.Path
	}
	owner, owned := folderowner.ParsePlaced(key, view.Path)
	if !owned {
		return changefolder.Folder{}, false, nil
	}
	view.Kind = changefolder.Kind(owner.Kind)
	at, err := f.checkoutOf(owner, view.Path)
	if err != nil {
		return changefolder.Folder{}, false, err
	}
	view.Branch, view.Head = at.Branch, at.Head
	if view.Locked, err = f.locks.Locked(key); err != nil {
		return changefolder.Folder{}, false, fmt.Errorf("app: lock of %s: %w", key, err)
	}
	return view, true, nil
}

func (f worktreeFolders) checkoutOf(
	owner folderowner.Owner,
	path string,
) (
	found checkout.Entry,
	err error,
) {
	if owner.Kind == folderowner.KindPlaceholder {
		return checkout.Entry{Branch: owner.Branch}, nil
	}
	entries, err := f.worktrees.List(owner.Root)
	if err != nil {
		return checkout.Entry{}, fmt.Errorf("app: list worktrees of %s: %w", owner.Root, err)
	}
	at := slices.IndexFunc(entries, func(entry checkout.Entry) bool {
		return entry.Path == path
	})
	if at < 0 {
		return checkout.Entry{}, nil
	}
	return entries[at], nil
}

func ancestorsOf(
	listed []spec.Folder,
	key string,
) (keys []string) {
	for next := parentKey(listed, key); next != "" && !slices.Contains(keys, next); next = parentKey(listed, next) {
		keys = append(keys, next)
	}
	return keys
}

func parentKey(
	listed []spec.Folder,
	key string,
) string {
	index := slices.IndexFunc(listed, func(candidate spec.Folder) bool {
		return candidate.Spec.Key == key
	})
	if index < 0 || listed[index].Spec.Parent == nil {
		return ""
	}
	return *listed[index].Spec.Parent
}
