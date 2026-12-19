package discard

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type folderView struct {
	index  Folders
	locks  wirefolder.Locks
	lister Lister
	logger discard.Logger
}

func (f folderView) List(space string) (
	listed []discard.Folder,
	err error,
) {
	stored, err := f.index.List(space)
	if err != nil {
		return nil, err
	}
	branches := map[string][]worktree.Entry{}
	for _, entry := range stored {
		view, err := f.viewOf(entry.Spec, branches)
		if err != nil {
			return nil, err
		}
		listed = append(listed, view)
	}
	return listed, nil
}

func (f folderView) Reparent(
	space string,
	key string,
	parent string,
) error {
	stored, err := f.index.List(space)
	if err != nil {
		return err
	}
	for _, entry := range stored {
		if entry.Spec.Key == key {
			entry.Spec.Parent = parentOf(parent)
			_, err = f.index.Upsert(entry.Spec, &entry.Rev)
			return err
		}
	}
	return fmt.Errorf("discard: reparent: no folder %s", key)
}

func parentOf(parent string) *string {
	if parent == "" {
		return nil
	}
	return &parent
}

func (f folderView) Remove(
	space string,
	key string,
) error {
	return f.index.Remove(space, key)
}

func (f folderView) viewOf(
	specValue hostfolder.Spec,
	branches map[string][]worktree.Entry,
) (
	view discard.Folder,
	err error,
) {
	view = discard.Folder{
		Key:   specValue.Key,
		Label: specValue.Style.Label,
		Kind:  discard.KindUser,
		Busy:  specValue.State.Phase == hostfolder.PhaseBusy,
	}
	if specValue.Parent != nil {
		view.Parent = *specValue.Parent
	}
	if specValue.Path != nil {
		view.Path = *specValue.Path
	}
	owner, found := folder.ParseKey(specValue.Key)
	if !found {
		return view, nil
	}
	view.Kind, view.Root = discard.Kind(owner.Kind), owner.Root
	if owner.Kind == folder.KindRepo {
		return view, nil
	}
	view.Branch = owner.Branch
	if owner.Kind == folder.KindWorktree {
		view.Branch = f.branchAt(owner, branches)
	}
	view.Locked, err = f.locks.Locked(specValue.Key)
	return view, err
}

func (f folderView) branchAt(
	owner folder.Owner,
	cache map[string][]worktree.Entry,
) string {
	entries, cached := cache[owner.Root]
	if !cached {
		listed, err := f.lister.List(owner.Root)
		if err != nil {
			f.logger.Warn("discard: list worktrees of " + owner.Root + " (continuing): " + err.Error())
		}
		entries = listed
		cache[owner.Root] = entries
	}
	for _, entry := range entries {
		if filepath.Clean(entry.Path) == filepath.Clean(owner.Path) {
			return entry.Branch
		}
	}
	return ""
}
