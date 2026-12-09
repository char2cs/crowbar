package provision

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) NewThread(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	if call.RetryOf != "" {
		return s.Retry(call, raw)
	}
	values, err := decodeValues(raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	switch values.Where {
	case WhereWorktree:
		return s.inWorktree(call)
	case WhereNewBranch:
		return s.onNewBranch(call, values.Name)
	case WhereImport:
		return s.onImport(call, values)
	}
	return guest.ActionResult{}, guest.Invalid("unknown destination " + string(values.Where))
}

func (s *Service) inWorktree(call guest.Call) (
	result guest.ActionResult,
	err error,
) {
	owner, found := s.owner(call.FolderKey)
	if !found || owner.Kind == KindPlaceholder {
		return guest.ActionResult{}, guest.Invalid("this row has no worktree")
	}
	return folderResult(call.FolderKey)
}

func (s *Service) onImport(
	call guest.Call,
	values Values,
) (
	result guest.ActionResult,
	err error,
) {
	if values.Remote == "" {
		return guest.ActionResult{}, guest.Invalid("pick a branch to import")
	}
	key, err := s.deps.Importer.Import(call, ImportRequest{Branch: values.Remote, Lock: values.Lock})
	if err != nil {
		return guest.ActionResult{}, err
	}
	return folderResult(key)
}

func (s *Service) onNewBranch(
	call guest.Call,
	name string,
) (
	result guest.ActionResult,
	err error,
) {
	if call.PendingThreadID == "" {
		return guest.ActionResult{}, guest.Invalid("a new branch needs a pending thread")
	}
	owner, found := s.owner(call.FolderKey)
	if !found || owner.Kind == KindPlaceholder {
		return guest.ActionResult{}, guest.Invalid("this row cannot start a branch")
	}
	parent, err := s.parentAt(dirOf(owner))
	if err != nil {
		return guest.ActionResult{}, err
	}
	branch, path, err := s.target(call, owner.Root, name)
	if err != nil {
		return guest.ActionResult{}, err
	}
	key := s.deps.Keys.Worktree(owner.Root, path)
	err = s.execute(attempt{
		space:    call.SpaceID,
		repo:     owner.Root,
		branch:   branch,
		parent:   parent,
		strategy: strategyCreate,
		spec: Spec{
			Key:       key,
			Parent:    &call.FolderKey,
			Path:      &path,
			Style:     worktreeStyle(branch),
			ForThread: &call.PendingThreadID,
		},
	})
	if err != nil {
		return guest.ActionResult{}, err
	}
	return folderResult(key)
}

func (s *Service) target(
	call guest.Call,
	repo string,
	name string,
) (
	branch string,
	path string,
	err error,
) {
	if name == "" {
		pending, found, err := s.pendingWorktree(call)
		if err != nil {
			return "", "", err
		}
		if found {
			return pending.Style.Label, *pending.Path, nil
		}
	}
	branch, err = s.branchFor(repo, name)
	if err != nil {
		return "", "", err
	}
	path, err = s.deps.Allocator.AllocatePath(call.SpaceID, hintOf(branch))
	if err != nil {
		return "", "", fmt.Errorf("provision: allocate path: %w", err)
	}
	return branch, path, nil
}

func (s *Service) pendingWorktree(call guest.Call) (
	spec Spec,
	found bool,
	err error,
) {
	specs, err := s.deps.Listing.List(call.SpaceID)
	if err != nil {
		return Spec{}, false, fmt.Errorf("provision: list folders: %w", err)
	}
	for _, listed := range specs {
		if pendingFor(listed, call) {
			return listed, true, nil
		}
	}
	return Spec{}, false, nil
}

func pendingFor(
	spec Spec,
	call guest.Call,
) bool {
	if spec.Path == nil || spec.Parent == nil {
		return false
	}
	if spec.ForThread == nil {
		return false
	}
	return *spec.Parent == call.FolderKey && *spec.ForThread == call.PendingThreadID
}

func (s *Service) parentAt(dir string) (
	parent Parent,
	err error,
) {
	branch, err := s.branchAt(dir)
	if err != nil {
		return Parent{}, err
	}
	return Parent{Branch: branch, Worktree: dir}, nil
}

func worktreeStyle(branch string) Style {
	return Style{Font: FontText, Label: branch, TitleFrom: TitleFromThread}
}

func folderResult(key string) (
	result guest.ActionResult,
	err error,
) {
	encoded, err := json.Marshal(folderValue{Folder: key})
	if err != nil {
		return guest.ActionResult{}, fmt.Errorf("provision: encode result: %w", err)
	}
	return guest.ActionResult{Value: string(encoded)}, nil
}
