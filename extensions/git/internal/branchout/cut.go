package branchout

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	operationKind = "git.worktree-add"
	busyLabel     = "Creating worktree"
	headRev       = "HEAD"

	noBranch     = "branch-out needs a branch name"
	noPending    = "no branch-out is pending for this thread"
	noCheckout   = "branch-out needs the thread's working directory"
	noParent     = "branch-out needs the folder the thread sits in"
	noteTemplate = "You are on branch %s, which starts from commit %s. This branch is yours: " +
		"if its name does not say what the work is, rename it with set_branch_name to a short descriptive one."
)

func (s *Service) Cut(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	c, err := s.prepare(call, raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	note, err := s.run(c)
	if err != nil {
		return answer.ActionResult{}, s.fail(c, err)
	}
	return noteResult(note)
}

func (s *Service) prepare(
	call invocation.Call,
	raw string,
) (
	c cutting,
	err error,
) {
	values, err := decodeCutValues(raw)
	if err != nil {
		return cutting{}, err
	}
	if values.Branch == "" {
		return cutting{}, problem.Invalid(noBranch)
	}
	if call.CWD == "" {
		return cutting{}, problem.Invalid(noCheckout)
	}
	if ownedKey(call) == "" {
		return cutting{}, problem.Invalid(noParent)
	}
	thread, err := s.deps.Threads.Get(call.ThreadID)
	if err != nil {
		return cutting{}, fmt.Errorf("branchout: read thread: %w", err)
	}
	target, found := s.deps.Keys.Parse(thread.PendingMove)
	if !found || target.Kind != KindWorktree {
		return cutting{}, problem.Invalid(noPending)
	}
	return cutting{
		space:  call.SpaceID,
		thread: call.ThreadID,
		turn:   thread.LastTurn,
		cwd:    call.CWD,
		branch: values.Branch,
		key:    thread.PendingMove,
		path:   target.Path,
		root:   target.Root,
		parent: ownedKey(call),
	}, nil
}

func (s *Service) run(c cutting) (
	note string,
	err error,
) {
	operation, err := s.deps.Operations.Start(operationKind, busyLabel, &c.key, &c.thread)
	if err != nil {
		return "", fmt.Errorf("branchout: start operation: %w", err)
	}
	sha, err := s.build(c)
	if err != nil {
		s.warn(operation.Fail(err.Error()))
		return "", err
	}
	s.warn(operation.Succeed())
	return fmt.Sprintf(noteTemplate, c.branch, sha), nil
}

func (s *Service) build(c cutting) (
	sha string,
	err error,
) {
	sha, err = s.deps.Worktrees.AddBranch(c.cwd, c.path, c.branch, headRev)
	if err != nil {
		return "", fmt.Errorf("branchout: add worktree: %w", err)
	}
	if err = s.publish(c); err != nil {
		s.deps.Worktrees.Remove(c.root, c.path)
		return "", err
	}
	return sha, nil
}

func (s *Service) publish(c cutting) error {
	if err := s.deps.Folders.Upsert(c.space, c.spec()); err != nil {
		return fmt.Errorf("branchout: upsert folder: %w", err)
	}
	if err := s.deps.Notices.Set(c.thread, arrived(c.branch, c.path, c.turn)); err != nil {
		s.warn(s.deps.Folders.Remove(c.space, c.key))
		return fmt.Errorf("branchout: set notice: %w", err)
	}
	return nil
}

func (s *Service) fail(
	c cutting,
	cause error,
) error {
	s.warn(s.deps.Notices.Set(c.thread, failed(c.branch, cause.Error(), c.turn)))
	var denied problem.Error
	if errors.As(cause, &denied) && denied.Kind == problem.KindNeedsApproval {
		return denied
	}
	return problem.Failed(cause.Error())
}

func (s *Service) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("branchout: " + err.Error())
}
