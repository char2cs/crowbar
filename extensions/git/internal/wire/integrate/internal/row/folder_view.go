package row

import (
	"errors"
	"fmt"
	"slices"

	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type FolderView struct {
	Folders Folders
	Lister  Lister
	Checker Checker
}

func (v FolderView) List(space string) (
	folders []kind.Folder,
	err error,
) {
	listed, err := v.Folders.List(space)
	if err != nil {
		return nil, err
	}
	branches := map[string][]worktree.Entry{}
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

func (v FolderView) SetState(
	space string,
	key string,
	state kind.State,
) error {
	return v.Folders.SetState(space, key, domainspec.State{Phase: domainspec.Phase(state.Phase), Detail: state.Detail})
}

func (v FolderView) Move(
	space string,
	key string,
	parent string,
) error {
	return v.Folders.Move(space, key, parent)
}

func (v FolderView) viewOf(
	entry domainspec.Folder,
	branches map[string][]worktree.Entry,
) (
	view kind.Folder,
	err error,
) {
	spec := entry.Spec
	view = kind.Folder{Key: spec.Key, Kind: kind.User, Busy: spec.State.Phase == domainspec.PhaseBusy}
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
	view.Kind = kind.Kind(owner.Kind)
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
