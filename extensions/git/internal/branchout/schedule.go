package branchout

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	notInRepository = "this thread is not in a repository"
	ownsBranch      = "This conversation already has its own branch; rename it with set_branch_name instead"
	needsThread     = "a branch needs a thread"
)

func (s *Service) schedule(
	call invocation.Call,
	name string,
) error {
	if call.ThreadID == "" {
		return problem.Invalid(needsThread)
	}
	owner, err := s.repository(call)
	if err != nil {
		return err
	}
	thread, err := s.deps.Threads.Get(call.ThreadID)
	if err != nil {
		return fmt.Errorf("branchout: read thread: %w", err)
	}
	if thread.PendingMove != "" {
		return nil
	}
	if err = s.requireNoBranch(call); err != nil {
		return err
	}
	return s.request(call, owner, name, thread)
}

func (s *Service) request(
	call invocation.Call,
	owner Owner,
	name string,
	thread Thread,
) error {
	branch, err := s.branchFor(owner.Root, name)
	if err != nil {
		return err
	}
	path, err := s.deps.Allocator.AllocatePath(call.SpaceID, hintOf(branch))
	if err != nil {
		return fmt.Errorf("branchout: allocate path: %w", err)
	}
	values, err := cutValues{Branch: branch}.encode()
	if err != nil {
		return err
	}
	target := s.deps.Keys.Worktree(owner.Root, path)
	if err = s.deps.Threads.Move(call.ThreadID, target, cutAction, values); err != nil {
		return fmt.Errorf("branchout: queue move: %w", err)
	}
	if err = s.deps.Notices.Set(call.ThreadID, becoming(branch, thread.LastTurn)); err != nil {
		return fmt.Errorf("branchout: set notice: %w", err)
	}
	return nil
}

func (s *Service) repository(call invocation.Call) (
	owner Owner,
	err error,
) {
	owner, found := s.deps.Keys.Parse(ownedKey(call))
	if !found || owner.Kind == KindPlaceholder {
		return Owner{}, problem.Refused(notInRepository)
	}
	return owner, nil
}

func (s *Service) requireNoBranch(call invocation.Call) error {
	specs, err := s.deps.Folders.List(call.SpaceID)
	if err != nil {
		return fmt.Errorf("branchout: list folders: %w", err)
	}
	drawn := slices.ContainsFunc(specs, func(spec Spec) bool {
		return spec.ForThread != nil && *spec.ForThread == call.ThreadID
	})
	if drawn {
		return problem.Refused(ownsBranch)
	}
	return nil
}

func ownedKey(call invocation.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}
