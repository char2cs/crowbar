package row

import (
	"errors"
	"fmt"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/remote"
)

type folderView struct {
	Folders  Folders
	Branches Lookup
	Checker  remote.Checker
}

func (v folderView) List(space string) (
	folders []row.Folder,
	err error,
) {
	listed, err := v.Folders.List(space)
	if err != nil {
		return nil, err
	}
	known := map[string][]checkout.Entry{}
	folders = make([]row.Folder, 0, len(listed))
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
	return v.Folders.Move(space, key, parent)
}

func (v folderView) viewOf(
	entry spec.Folder,
	known map[string][]checkout.Entry,
) (
	view row.Folder,
	err error,
) {
	item := entry.Spec
	view = row.Folder{ID: entry.ID, Key: item.Key, Busy: item.State.Phase == spec.PhaseBusy}
	if item.Parent != nil {
		view.Parent = *item.Parent
	}
	if item.Path != nil {
		view.Path = *item.Path
	}
	owner, owned := folderowner.ParsePlaced(item.Key, view.Path)
	if !owned {
		return view, nil
	}
	view.Root = owner.Root
	view.Branch, err = v.Branches.BranchOf(owner, view.Path, known)
	if err != nil {
		return view, err
	}
	if owner.Kind == folderowner.KindRepo || owner.Kind == folderowner.KindWorktree {
		view.Kind = row.Kind(owner.Kind)
	}
	view.Locked, err = Locked(v.Checker, item.Key)
	return view, err
}

func Locked(
	checker remote.Checker,
	key string,
) (
	locked bool,
	err error,
) {
	err = checker.Check(key, scope.Rename)
	var refused veto.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("schedule: check lock of %s: %w", key, err)
	}
	return false, nil
}

func New(
	folders Folders,
	branches Lookup,
	checker remote.Checker,
) row.Folders {
	return folderView{
		Folders:  folders,
		Branches: branches,
		Checker:  checker,
	}
}
