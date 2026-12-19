package schedule

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type folderView struct {
	folders  Folders
	branches lookup
	checker  Checker
}

func (v folderView) List(space string) (
	folders []schedule.Folder,
	err error,
) {
	listed, err := v.folders.List(space)
	if err != nil {
		return nil, err
	}
	known := map[string][]worktree.Entry{}
	folders = make([]schedule.Folder, 0, len(listed))
	for _, entry := range listed {
		view, viewErr := v.viewOf(entry, known)
		if viewErr != nil {
			return nil, viewErr
		}
		folders = append(folders, view)
	}
	return folders, nil
}

func (v folderView) Reparent(
	space string,
	key string,
	parent string,
) error {
	return v.folders.Move(space, key, parent)
}

func (v folderView) viewOf(
	entry hostfolder.Folder,
	known map[string][]worktree.Entry,
) (
	view schedule.Folder,
	err error,
) {
	specValue := entry.Spec
	view = schedule.Folder{ID: entry.ID, Key: specValue.Key, Busy: specValue.State.Phase == hostfolder.PhaseBusy}
	if specValue.Parent != nil {
		view.Parent = *specValue.Parent
	}
	if specValue.Path != nil {
		view.Path = *specValue.Path
	}
	owner, owned := folder.ParseKey(specValue.Key)
	if !owned {
		return view, nil
	}
	view.Root = owner.Root
	view.Branch, err = v.branches.branchOf(owner, view.Path, known)
	if err != nil {
		return view, err
	}
	if owner.Kind == folder.KindRepo || owner.Kind == folder.KindWorktree {
		view.Kind = schedule.Kind(owner.Kind)
	}
	view.Locked, err = v.locked(specValue.Key)
	return view, err
}

func (v folderView) locked(key string) (
	locked bool,
	err error,
) {
	err = v.checker.Check(key, scope.Rename)
	var refused veto.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("schedule: check lock of %s: %w", key, err)
	}
	return false, nil
}
