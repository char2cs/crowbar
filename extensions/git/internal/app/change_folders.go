package app

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type folderLister interface {
	List(space string) (folders []hostfolder.Folder, err error)
}

type changeFolders struct {
	folders   folderLister
	worktrees *worktree.Service
	locks     wirefolder.Locks
}

func (f changeFolders) Find(
	space string,
	key string,
) (
	found change.Folder,
	ok bool,
	err error,
) {
	listed, err := f.folders.List(space)
	if err != nil {
		return change.Folder{}, false, fmt.Errorf("app: list folders of %s: %w", space, err)
	}
	return f.viewOf(listed, key)
}

func (f changeFolders) OwnedParent(
	space string,
	key string,
) (
	parent change.Folder,
	ok bool,
	err error,
) {
	listed, err := f.folders.List(space)
	if err != nil {
		return change.Folder{}, false, fmt.Errorf("app: list folders of %s: %w", space, err)
	}
	for _, ancestor := range ancestorsOf(listed, key) {
		if _, owned := folder.ParseKey(ancestor); owned {
			return f.viewOf(listed, ancestor)
		}
	}
	return change.Folder{}, false, nil
}

func (f changeFolders) viewOf(
	listed []hostfolder.Folder,
	key string,
) (
	view change.Folder,
	ok bool,
	err error,
) {
	index := slices.IndexFunc(listed, func(candidate hostfolder.Folder) bool {
		return candidate.Spec.Key == key
	})
	owner, owned := folder.ParseKey(key)
	if index < 0 || !owned {
		return change.Folder{}, false, nil
	}
	specValue := listed[index].Spec
	view = change.Folder{
		Key:     key,
		Kind:    change.Kind(owner.Kind),
		Merging: specValue.State.Phase == hostfolder.PhaseBusy,
	}
	if specValue.Path != nil {
		view.Path = *specValue.Path
	}
	if view.Branch, err = f.branchOf(owner, view.Path); err != nil {
		return change.Folder{}, false, err
	}
	if view.Locked, err = f.locks.Locked(key); err != nil {
		return change.Folder{}, false, fmt.Errorf("app: lock of %s: %w", key, err)
	}
	return view, true, nil
}

func (f changeFolders) branchOf(
	owner folder.Owner,
	path string,
) (
	branch string,
	err error,
) {
	if owner.Kind == folder.KindPlaceholder {
		return owner.Branch, nil
	}
	entries, err := f.worktrees.List(owner.Root)
	if err != nil {
		return "", fmt.Errorf("app: list worktrees of %s: %w", owner.Root, err)
	}
	at := slices.IndexFunc(entries, func(entry worktree.Entry) bool {
		return entry.Path == path
	})
	if at < 0 {
		return "", nil
	}
	return entries[at].Branch, nil
}

func ancestorsOf(
	listed []hostfolder.Folder,
	key string,
) (keys []string) {
	for next := parentKey(listed, key); next != "" && !slices.Contains(keys, next); next = parentKey(listed, next) {
		keys = append(keys, next)
	}
	return keys
}

func parentKey(
	listed []hostfolder.Folder,
	key string,
) string {
	index := slices.IndexFunc(listed, func(candidate hostfolder.Folder) bool {
		return candidate.Spec.Key == key
	})
	if index < 0 || listed[index].Spec.Parent == nil {
		return ""
	}
	return *listed[index].Spec.Parent
}
