package branchimport

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	reasonNotHeld   = "this row has no held branch"
	reasonNoFolder  = "no folder %s"
	reasonAddFailed = "worktree add: %v"
	parentPrefix    = ".."
)

func (s *Service) Detach(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	owner, owned := folder.ParseKey(call.FolderKey)
	if !owned || owner.Kind == folder.KindRepo {
		return guest.ActionResult{}, guest.Invalid(reasonNotHeld)
	}
	known, err := s.rosterOf(call.SpaceID, owner.Root)
	if err != nil {
		return guest.ActionResult{}, err
	}
	stored, found := known.byKey[call.FolderKey]
	if !found {
		return guest.ActionResult{}, guest.Error{Kind: guest.KindNotFound, Message: fmt.Sprintf(reasonNoFolder, call.FolderKey)}
	}
	branch := branchOf(owner, stored.Spec)
	if err = s.release(call, owner.Root, branch); err != nil {
		return guest.ActionResult{}, err
	}
	return guest.ActionResult{}, s.rehome(call, owner.Root, branch, stored)
}

func (s *Service) release(
	call guest.Call,
	repo string,
	branch string,
) error {
	holder, err := s.deps.Holders.ResolveHolder(repo, branch)
	if err != nil {
		return fmt.Errorf("branchimport: resolve holder of %s: %w", branch, err)
	}
	switch {
	case holder.Kind == worktree.Free:
		return nil
	case holder.Kind == worktree.HeldByManaged:
		return guest.Failed(reasonHeldManaged)
	case !inside(call.SpaceRoot, holder.Path):
		return guest.Failed(reasonHeldOutside)
	}
	if err = s.deps.Detacher.Detach(holder.Path); err != nil {
		return fmt.Errorf("branchimport: detach %s: %w", holder.Path, err)
	}
	return nil
}

func (s *Service) rehome(
	call guest.Call,
	repo string,
	branch string,
	stored folder.Stored,
) error {
	operation, err := s.deps.Operations.Start(operationKind, busyLabel, &call.FolderKey, nil)
	if err != nil {
		return fmt.Errorf("branchimport: start operation: %w", err)
	}
	if err = s.readd(call, repo, branch, stored); err != nil {
		s.warn(operation.Fail(err.Error()))
		return err
	}
	s.warn(operation.Succeed())
	return nil
}

func (s *Service) readd(
	call guest.Call,
	repo string,
	branch string,
	stored folder.Stored,
) error {
	path, err := s.allocate(call.SpaceID, branch)
	if err != nil {
		return err
	}
	if _, err = s.deps.Checkouts.AddExisting(repo, path, branch); err != nil {
		return guest.Failed(fmt.Sprintf(reasonAddFailed, err))
	}
	spec := stored.Spec
	spec.Path = &path
	spec.State = folder.State{Phase: folder.PhaseReady}
	ready, err := s.upsert(call.SpaceID, spec, stored.Rev)
	if err != nil {
		return err
	}
	s.warn(s.offer(ready.ID, nil))
	return nil
}

func inside(
	root string,
	path string,
) bool {
	relative, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	if err != nil {
		return false
	}
	return relative != parentPrefix && !strings.HasPrefix(relative, parentPrefix+string(filepath.Separator))
}
