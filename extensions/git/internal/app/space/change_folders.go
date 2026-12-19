package space

import (
	"fmt"
	"slices"

	changefolder "github.com/char2cs/crowbar/extensions/git/internal/change/folder"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type ChangeFolders struct {
	Folders   *hostfolder.Port
	Worktrees *worktree.Service
	Locks     wirefolder.Locks
}

func (f ChangeFolders) Find(
	space string,
	key string,
) (
	found changefolder.Folder,
	ok bool,
	err error,
) {
	listed, err := f.Folders.List(space)
	if err != nil {
		return changefolder.Folder{}, false, fmt.Errorf("app: list folders of %s: %w", space, err)
	}
	return f.viewOf(listed, key)
}

func (f ChangeFolders) OwnedParent(
	space string,
	key string,
) (
	parent changefolder.Folder,
	ok bool,
	err error,
) {
	listed, err := f.Folders.List(space)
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

func (f ChangeFolders) viewOf(
	listed []domainspec.Folder,
	key string,
) (
	view changefolder.Folder,
	ok bool,
	err error,
) {
	index := slices.IndexFunc(listed, func(candidate domainspec.Folder) bool {
		return candidate.Spec.Key == key
	})
	owner, owned := folderowner.ParseKey(key)
	if index < 0 || !owned {
		return changefolder.Folder{}, false, nil
	}
	spec := listed[index].Spec
	view = changefolder.Folder{
		Key:     key,
		Kind:    changefolder.Kind(owner.Kind),
		Merging: spec.State.Phase == domainspec.PhaseBusy,
	}
	if spec.Path != nil {
		view.Path = *spec.Path
	}
	if view.Branch, err = f.branchOf(owner, view.Path); err != nil {
		return changefolder.Folder{}, false, err
	}
	if view.Locked, err = f.Locks.Locked(key); err != nil {
		return changefolder.Folder{}, false, fmt.Errorf("app: lock of %s: %w", key, err)
	}
	return view, true, nil
}

func (f ChangeFolders) branchOf(
	owner folderowner.Owner,
	path string,
) (
	branch string,
	err error,
) {
	if owner.Kind == folderowner.KindPlaceholder {
		return owner.Branch, nil
	}
	entries, err := f.Worktrees.List(owner.Root)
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
	listed []domainspec.Folder,
	key string,
) (keys []string) {
	for next := parentKey(listed, key); next != "" && !slices.Contains(keys, next); next = parentKey(listed, next) {
		keys = append(keys, next)
	}
	return keys
}

func parentKey(
	listed []domainspec.Folder,
	key string,
) string {
	index := slices.IndexFunc(listed, func(candidate domainspec.Folder) bool {
		return candidate.Spec.Key == key
	})
	if index < 0 || listed[index].Spec.Parent == nil {
		return ""
	}
	return *listed[index].Spec.Parent
}
