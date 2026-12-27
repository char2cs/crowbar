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

func (v folderView) Outline(space string) (
	folders []row.Folder,
	err error,
) {
	listed, err := v.Folders.List(space)
	if err != nil {
		return nil, err
	}
	folders = make([]row.Folder, 0, len(listed))
	for _, entry := range listed {
		outline := outlineOf(entry)
		if outline.Locked, err = Locked(v.Checker, outline.Key); err != nil {
			return nil, err
		}
		folders = append(folders, outline)
	}
	return folders, nil
}

func (v folderView) Near(
	space string,
	key string,
) (
	folders []row.Folder,
	err error,
) {
	outline, err := v.Outline(space)
	if err != nil {
		return nil, err
	}
	target, found := row.ByKey(outline, key)
	if !found || target.Root == "" {
		return nil, nil
	}
	known := map[string][]checkout.Entry{}
	for _, folder := range outline {
		if folder.Root != target.Root {
			continue
		}
		owner, _ := folderowner.ParsePlaced(folder.Key, folder.Path)
		folder.Branch, err = v.Branches.BranchOf(owner, folder.Path, known)
		if err != nil {
			return nil, err
		}
		folders = append(folders, folder)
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

func outlineOf(entry spec.Folder) (outline row.Folder) {
	item := entry.Spec
	outline = row.Folder{ID: entry.ID, Key: item.Key, Busy: item.State.Phase == spec.PhaseBusy}
	if item.Parent != nil {
		outline.Parent = *item.Parent
	}
	if item.Path != nil {
		outline.Path = *item.Path
	}
	owner, owned := folderowner.ParsePlaced(item.Key, outline.Path)
	if !owned {
		return outline
	}
	outline.Root = owner.Root
	if owner.Kind != folderowner.KindPlaceholder {
		outline.Kind = row.Kind(owner.Kind)
	}
	return outline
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
