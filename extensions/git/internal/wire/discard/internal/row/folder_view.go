package row

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type folderView struct {
	Index  Folders
	Locks  wirefolder.Locks
	Lister Lister
	Logger port.Logger
}

func (f folderView) List(space string) (
	listed []tree.Folder,
	err error,
) {
	stored, err := f.Index.List(space)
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
	stored, err := f.Index.List(space)
	if err != nil {
		return err
	}
	for _, entry := range stored {
		if entry.Spec.Key == key {
			entry.Spec.Parent = parentOf(parent)
			_, err = f.Index.Upsert(entry.Spec, &entry.Rev)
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
	return f.Index.Remove(space, key)
}

func (f folderView) viewOf(
	spec domainfolder.Spec,
	branches map[string][]worktree.Entry,
) (
	view tree.Folder,
	err error,
) {
	view = tree.Folder{
		Key:   spec.Key,
		Label: spec.Style.Label,
		Kind:  tree.KindUser,
		Busy:  spec.State.Phase == domainfolder.PhaseBusy,
	}
	if spec.Parent != nil {
		view.Parent = *spec.Parent
	}
	if spec.Path != nil {
		view.Path = *spec.Path
	}
	owner, found := domainowner.ParseKey(spec.Key)
	if !found {
		return view, nil
	}
	view.Kind, view.Root = tree.Kind(owner.Kind), owner.Root
	if owner.Kind == domainowner.KindRepo {
		return view, nil
	}
	view.Branch = owner.Branch
	if owner.Kind == domainowner.KindWorktree {
		view.Branch = f.branchAt(owner, branches)
	}
	view.Locked, err = f.Locks.Locked(spec.Key)
	return view, err
}

func (f folderView) branchAt(
	owner domainowner.Owner,
	cache map[string][]worktree.Entry,
) string {
	entries, cached := cache[owner.Root]
	if !cached {
		listed, err := f.Lister.List(owner.Root)
		if err != nil {
			f.Logger.Warn("discard: list worktrees of " + owner.Root + " (continuing): " + err.Error())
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
