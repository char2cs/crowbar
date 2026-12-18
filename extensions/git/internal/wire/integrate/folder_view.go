package integrate

import (
	"errors"
	"fmt"
	"slices"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type folderView struct {
	folders Folders
	lister  Lister
	checker Checker
}

func (v folderView) List(space string) (
	folders []integrate.Folder,
	err error,
) {
	listed, err := v.folders.List(space)
	if err != nil {
		return nil, err
	}
	branches := map[string][]worktree.Entry{}
	folders = make([]integrate.Folder, 0, len(listed))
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
	state integrate.State,
) error {
	return v.folders.SetState(space, key, hostfolder.State{Phase: hostfolder.Phase(state.Phase), Detail: state.Detail})
}

func (v folderView) Move(
	space string,
	key string,
	parent string,
) error {
	return v.folders.Move(space, key, parent)
}

func (v folderView) viewOf(
	entry hostfolder.Folder,
	branches map[string][]worktree.Entry,
) (
	view integrate.Folder,
	err error,
) {
	spec := entry.Spec
	view = integrate.Folder{Key: spec.Key, Kind: integrate.KindUser, Busy: spec.State.Phase == hostfolder.PhaseBusy}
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
	view.Kind = integrate.Kind(owner.Kind)
	view.Root = owner.Root
	view.Branch, err = v.branchOf(owner, view.Path, branches)
	if err != nil {
		return view, err
	}
	view.Locked, err = v.locked(spec.Key)
	return view, err
}

func (v folderView) branchOf(
	owner folderowner.Owner,
	path string,
	branches map[string][]worktree.Entry,
) (
	branch string,
	err error,
) {
	if owner.Kind == folderowner.KindPlaceholder {
		return owner.Branch, nil
	}
	if path == "" {
		return "", nil
	}
	entries, known := branches[owner.Root]
	if !known {
		entries, err = v.lister.List(owner.Root)
		if err != nil {
			return "", fmt.Errorf("integrate: list worktrees of %s: %w", owner.Root, err)
		}
		branches[owner.Root] = entries
	}
	at := slices.IndexFunc(entries, func(candidate worktree.Entry) bool { return candidate.Path == path })
	if at < 0 {
		return "", nil
	}
	return entries[at].Branch, nil
}

func (v folderView) locked(key string) (
	locked bool,
	err error,
) {
	err = v.checker.Check(key, lock.Rename)
	var refused lock.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("integrate: check lock of %s: %w", key, err)
	}
	return false, nil
}
