package row

import (
	"errors"
	"fmt"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type FolderView struct {
	Folders  Folders
	Branches Lookup
	Checker  remote.Checker
}

func (v FolderView) List(space string) (
	folders []schedule.Folder,
	err error,
) {
	listed, err := v.Folders.List(space)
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

func (v FolderView) Reparent(
	space string,
	key string,
	parent string,
) error {
	return v.Folders.Move(space, key, parent)
}

func (v FolderView) viewOf(
	entry domainspec.Folder,
	known map[string][]worktree.Entry,
) (
	view schedule.Folder,
	err error,
) {
	spec := entry.Spec
	view = schedule.Folder{ID: entry.ID, Key: spec.Key, Busy: spec.State.Phase == domainspec.PhaseBusy}
	if spec.Parent != nil {
		view.Parent = *spec.Parent
	}
	if spec.Path != nil {
		view.Path = *spec.Path
	}
	owner, owned := folderowner.ParseKey(spec.Key)
	if !owned {
		return view, nil
	}
	view.Root = owner.Root
	view.Branch, err = v.Branches.BranchOf(owner, view.Path, known)
	if err != nil {
		return view, err
	}
	if owner.Kind == folderowner.KindRepo || owner.Kind == folderowner.KindWorktree {
		view.Kind = schedule.Kind(owner.Kind)
	}
	view.Locked, err = v.locked(spec.Key)
	return view, err
}

func (v FolderView) locked(key string) (
	locked bool,
	err error,
) {
	err = v.Checker.Check(key, scope.Rename)
	var refused veto.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("schedule: check lock of %s: %w", key, err)
	}
	return false, nil
}
