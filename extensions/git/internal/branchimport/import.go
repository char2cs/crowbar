package branchimport

import (
	"fmt"
	"strings"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

const (
	reasonNoRepository    = "this row is not in a repository"
	reasonNoPendingThread = "an import needs a pending thread"
	reasonDefaultBranch   = "%s is the repository's default branch"
	reasonImported        = "%s is already imported"
)

func (s *Service) Import(
	call guest.Call,
	request provision.ImportRequest,
) (
	key string,
	err error,
) {
	t, err := s.targetOf(call, request.Branch)
	if err != nil {
		return "", err
	}
	stored, buildErr := s.settle(t)
	lockErr := s.lockRequested(request, stored)
	if buildErr != nil {
		s.warn(lockErr)
		return "", buildErr
	}
	if lockErr != nil {
		return "", lockErr
	}
	return t.key, nil
}

func (s *Service) targetOf(
	call guest.Call,
	branch string,
) (
	t target,
	err error,
) {
	owner, owned := folderowner.ParseKey(call.FolderKey)
	if !owned || owner.Kind == folderowner.KindPlaceholder {
		return target{}, guest.Invalid(reasonNoRepository)
	}
	if call.PendingThreadID == "" {
		return target{}, guest.Invalid(reasonNoPendingThread)
	}
	defaultBranch := s.deps.Defaults.DefaultBranch(owner.Root)
	if branch == defaultBranch {
		return target{}, guest.Invalid(fmt.Sprintf(reasonDefaultBranch, branch))
	}
	known, err := s.rosterOf(call.SpaceID, owner.Root)
	if err != nil {
		return target{}, err
	}
	path, err := s.allocate(call.SpaceID, branch)
	if err != nil {
		return target{}, err
	}
	t = target{
		call:          call,
		repo:          owner.Root,
		branch:        branch,
		path:          path,
		key:           folderowner.WorktreeKey(owner.Root, path),
		defaultBranch: defaultBranch,
		roster:        known,
	}
	if holder, taken := known.byBranch[branch]; taken && holder != t.key {
		return target{}, guest.Refused(fmt.Sprintf(reasonImported, branch))
	}
	return t, nil
}

func (s *Service) settle(t target) (
	stored store.Stored,
	err error,
) {
	prior := t.roster.byKey[t.key]
	if prior.Spec.State.Phase == record.PhaseReady {
		return prior, nil
	}
	nested := s.nest(t)
	thread := t.call.PendingThreadID
	return s.provisionBranch(t.attempt(t.branch, t.path, nested.parentOf(t.branch), &thread))
}

func (s *Service) lockRequested(
	request provision.ImportRequest,
	stored store.Stored,
) error {
	if !request.Lock || stored.ID == "" {
		return nil
	}
	err := s.deps.Locks.Lock(lock.Folder{ID: stored.ID, Owner: stored.Spec.Key, Kind: lock.KindWorktree})
	if err != nil {
		return fmt.Errorf("branchimport: lock %s: %w", stored.Spec.Key, err)
	}
	return nil
}

func (s *Service) allocate(
	space string,
	branch string,
) (
	path string,
	err error,
) {
	path, err = s.deps.Allocator.AllocatePath(space, hintOf(branch))
	if err != nil {
		return "", fmt.Errorf("branchimport: allocate path: %w", err)
	}
	return path, nil
}

func hintOf(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}

func (s *Service) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("branchimport: " + err.Error())
}
