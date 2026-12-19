package row

import (
	"errors"
	"fmt"
	"slices"

	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type FolderView struct {
	Folders Folders
	Lister  Lister
	Checker Checker
}

func (v FolderView) List(space string) (
	folders []integrate.Folder,
	err error,
) {
	listed, err := v.Folders.List(space)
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

func (v FolderView) SetState(
	space string,
	key string,
	state integrate.State,
) error {
	return v.Folders.SetState(space, key, hostfolder.State{Phase: hostfolder.Phase(state.Phase), Detail: state.Detail})
}

func (v FolderView) Move(
	space string,
	key string,
	parent string,
) error {
	return v.Folders.Move(space, key, parent)
}

func (v FolderView) viewOf(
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
	owner, owned := domainowner.ParseKey(spec.Key)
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

func (v FolderView) branchOf(
	owner domainowner.Owner,
	path string,
	branches map[string][]worktree.Entry,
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
	at := slices.IndexFunc(entries, func(candidate worktree.Entry) bool { return candidate.Path == path })
	if at < 0 {
		return "", nil
	}
	return entries[at].Branch, nil
}

func (v FolderView) locked(key string) (
	locked bool,
	err error,
) {
	err = v.Checker.Check(key, lock.Rename)
	var refused lock.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("integrate: check lock of %s: %w", key, err)
	}
	return false, nil
}
