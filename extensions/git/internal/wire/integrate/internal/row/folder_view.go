package row

import (
	"errors"
	"fmt"
	"slices"

	port "github.com/char2cs/crowbar/extensions/git/internal/integrate/port"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
)

type folderView struct {
	Folders Folders
	Lister  Lister
	Checker Checker
}

func (v folderView) List(space string) (
	folders []kind.Folder,
	err error,
) {
	listed, err := v.Folders.List(space)
	if err != nil {
		return nil, err
	}
	branches := map[string][]checkout.Entry{}
	folders = make([]kind.Folder, 0, len(listed))
	for _, entry := range listed {
		view, viewErr := v.viewOf(entry, branches)
		if viewErr != nil {
			return nil, viewErr
		}
		folders = append(folders, view)
	}
	return folders, nil
}

func (v folderView) SetState(
	space string,
	key string,
	state kind.State,
) error {
	return v.Folders.SetState(space, key, spec.State{Phase: spec.Phase(state.Phase), Detail: state.Detail})
}

func (v folderView) Move(
	space string,
	key string,
	parent string,
) error {
	return v.Folders.Move(space, key, parent)
}

func (v folderView) viewOf(
	entry spec.Folder,
	branches map[string][]checkout.Entry,
) (
	view kind.Folder,
	err error,
) {
	item := entry.Spec
	view = kind.Folder{Key: item.Key, Kind: kind.User, Busy: item.State.Phase == spec.PhaseBusy}
	if item.Parent != nil {
		view.Parent = *item.Parent
	}
	if item.Path != nil {
		view.Path = *item.Path
	}
	owner, owned := domainowner.ParsePlaced(item.Key, view.Path)
	if !owned {
		return view, nil
	}
	view.Kind = kind.Kind(owner.Kind)
	view.Root = owner.Root
	view.Branch, err = v.branchOf(owner, view.Path, branches)
	if err != nil {
		return view, err
	}
	view.Locked, err = v.locked(item.Key)
	return view, err
}

func (v folderView) branchOf(
	owner domainowner.Owner,
	path string,
	branches map[string][]checkout.Entry,
) (
	branch string,
	err error,
) {
	if owner.Kind == domainowner.KindPlaceholder {
		return owner.Branch, nil
	}
	if path == "" {
		return "", nil
	}
	entries, known := branches[owner.Root]
	if !known {
		entries, err = v.Lister.List(owner.Root)
		if err != nil {
			return "", fmt.Errorf("integrate: list worktrees of %s: %w", owner.Root, err)
		}
		branches[owner.Root] = entries
	}
	at := slices.IndexFunc(entries, func(candidate checkout.Entry) bool { return candidate.Path == path })
	if at < 0 {
		return "", nil
	}
	return entries[at].Branch, nil
}

func (v folderView) locked(key string) (
	locked bool,
	err error,
) {
	err = v.Checker.Check(key, scope.Rename)
	var refused veto.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("integrate: check lock of %s: %w", key, err)
	}
	return false, nil
}

func New(
	folders Folders,
	lister Lister,
	checker Checker,
) port.Folders {
	return folderView{
		Folders: folders,
		Lister:  lister,
		Checker: checker,
	}
}
