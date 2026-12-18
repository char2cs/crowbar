package branchout

import (
	"errors"
	"fmt"

	branchoutcutting "github.com/char2cs/crowbar/extensions/git/internal/branchout/cutting"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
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
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	c, err := s.prepare(call, raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	note, err := s.run(c)
	if err != nil {
		return guest.ActionResult{}, s.fail(c, err)
	}
	return branchoutcutting.NoteResult(note)
}

func (s *Service) prepare(
	call guest.Call,
	raw string,
) (
	c branchoutcutting.Cutting,
	err error,
) {
	values, err := branchoutcutting.DecodeCutValues(raw)
	if err != nil {
		return branchoutcutting.Cutting{}, err
	}
	if values.Branch == "" {
		return branchoutcutting.Cutting{}, guest.Invalid(noBranch)
	}
	if call.CWD == "" {
		return branchoutcutting.Cutting{}, guest.Invalid(noCheckout)
	}
	if ownedKey(call) == "" {
		return branchoutcutting.Cutting{}, guest.Invalid(noParent)
	}
	thread, err := s.deps.Threads.Get(call.ThreadID)
	if err != nil {
		return branchoutcutting.Cutting{}, fmt.Errorf("branchout: read thread: %w", err)
	}
	target, found := s.deps.Keys.Parse(thread.PendingMove)
	if !found || target.Kind != owner.KindWorktree {
		return branchoutcutting.Cutting{}, guest.Invalid(noPending)
	}
	return branchoutcutting.Cutting{
		Space:  call.SpaceID,
		Thread: call.ThreadID,
		Turn:   thread.LastTurn,
		Cwd:    call.CWD,
		Branch: values.Branch,
		Key:    thread.PendingMove,
		Path:   target.Path,
		Root:   target.Root,
		Parent: ownedKey(call),
	}, nil
}

func (s *Service) run(c branchoutcutting.Cutting) (
	note string,
	err error,
) {
	operation, err := s.deps.Operations.Start(operationKind, busyLabel, &c.Key, &c.Thread)
	if err != nil {
		return "", fmt.Errorf("branchout: start operation: %w", err)
	}
	sha, err := s.build(c)
	if err != nil {
		s.warn(operation.Fail(err.Error()))
		return "", err
	}
	s.warn(operation.Succeed())
	return fmt.Sprintf(noteTemplate, c.Branch, sha), nil
}

func (s *Service) build(c branchoutcutting.Cutting) (
	sha string,
	err error,
) {
	sha, err = s.deps.Worktrees.AddBranch(c.Cwd, c.Path, c.Branch, headRev)
	if err != nil {
		return "", fmt.Errorf("branchout: add worktree: %w", err)
	}
	if err = s.publish(c); err != nil {
		s.deps.Worktrees.Remove(c.Root, c.Path)
		return "", err
	}
	return sha, nil
}

func (s *Service) publish(c branchoutcutting.Cutting) error {
	if err := s.deps.Folders.Upsert(c.Space, c.Spec()); err != nil {
		return fmt.Errorf("branchout: upsert folder: %w", err)
	}
	if err := s.deps.Notices.Set(c.Thread, notice.Arrived(c.Branch, c.Path, c.Turn)); err != nil {
		s.warn(s.deps.Folders.Remove(c.Space, c.Key))
		return fmt.Errorf("branchout: set notice: %w", err)
	}
	return nil
}

func (s *Service) fail(
	c branchoutcutting.Cutting,
	cause error,
) error {
	s.warn(s.deps.Notices.Set(c.Thread, notice.Failed(c.Branch, cause.Error(), c.Turn)))
	var denied guest.Error
	if errors.As(cause, &denied) && denied.Kind == guest.KindNeedsApproval {
		return denied
	}
	return guest.Failed(cause.Error())
}

func (s *Service) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("branchout: " + err.Error())
}

func (s *Service) Retry(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := branchoutcutting.DecodeCutValues(raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	return guest.ActionResult{}, s.schedule(call, values.Branch)
}
