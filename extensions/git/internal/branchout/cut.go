package branchout

import (
	"errors"
	"fmt"

	branchoutcutting "github.com/char2cs/crowbar/extensions/git/internal/branchout/cutting"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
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

func (s *branchOut) Cut(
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
	return branchoutcutting.NoteResult(note)
}

func (s *branchOut) prepare(
	call invocation.Call,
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
		return branchoutcutting.Cutting{}, problem.Invalid(noBranch)
	}
	thread, err := s.deps.Threads.Get(call.ThreadID)
	if err != nil {
		return branchoutcutting.Cutting{}, fmt.Errorf("branchout: read thread: %w", err)
	}
	target, found := s.deps.Keys.Parse(thread.PendingMove)
	if !found || target.Kind != owner.KindWorktree {
		return branchoutcutting.Cutting{}, problem.Invalid(noPending)
	}
	return s.rooted(call, branchoutcutting.Cutting{
		Space:      call.SpaceID,
		Thread:     call.ThreadID,
		Turn:       thread.LastTurn,
		Branch:     values.Branch,
		Repository: values.Repository,
		Key:        thread.PendingMove,
		Path:       target.Path,
		Root:       target.Root,
	})
}

func (s *branchOut) rooted(
	call invocation.Call,
	c branchoutcutting.Cutting,
) (
	rooted branchoutcutting.Cutting,
	err error,
) {
	if c.Repository != "" {
		return s.fromOutside(c)
	}
	c.Cwd, c.Parent = call.CWD, ownedKey(call)
	if c.Cwd == "" {
		return branchoutcutting.Cutting{}, problem.Invalid(noCheckout)
	}
	if c.Parent == "" {
		return branchoutcutting.Cutting{}, problem.Invalid(noParent)
	}
	return c, nil
}

func (s *branchOut) fromOutside(c branchoutcutting.Cutting) (
	rooted branchoutcutting.Cutting,
	err error,
) {
	parent, err := s.deps.Origins.Parent(c.Space, c.Root)
	if err != nil {
		return branchoutcutting.Cutting{}, fmt.Errorf("branchout: parent of the branch: %w", err)
	}
	c.Cwd, c.Parent = c.Root, parent
	return c, nil
}

func (s *branchOut) startOf(c branchoutcutting.Cutting) string {
	if c.Repository == "" {
		return headRev
	}
	return s.deps.Origins.Start(c.Root)
}

func (s *branchOut) run(c branchoutcutting.Cutting) (
	note string,
	err error,
) {
	operation, err := s.deps.Operations.Start(operationKind, busyLabel, &c.Key, &c.Thread)
	if err != nil {
		return "", fmt.Errorf("branchout: start operation: %w", err)
	}
	sha, err := s.build(c)
	if err != nil {
		s.warn(err)
		s.warn(operation.Fail(problem.Readable(err)))
		return "", err
	}
	s.warn(operation.Succeed())
	return fmt.Sprintf(noteTemplate, c.Branch, sha), nil
}

func (s *branchOut) build(c branchoutcutting.Cutting) (
	sha string,
	err error,
) {
	sha, err = s.deps.Worktrees.AddBranch(c.Cwd, c.Path, c.Branch, s.startOf(c))
	var taken *fault.BranchExistsError
	if errors.As(err, &taken) {
		return "", problem.Error{Kind: problem.KindFailed, Message: fmt.Sprintf(takenReason, c.Branch)}
	}
	if err != nil {
		return "", fmt.Errorf("branchout: add worktree: %w", err)
	}
	if err = s.publish(c); err != nil {
		s.deps.Worktrees.Remove(c.Root, c.Path)
		return "", err
	}
	return sha, nil
}

func (s *branchOut) publish(c branchoutcutting.Cutting) error {
	if err := s.deps.Folders.Upsert(c.Space, c.Spec()); err != nil {
		return fmt.Errorf("branchout: upsert folder: %w", err)
	}
	if err := s.deps.Notices.Set(c.Thread, notice.Arrived(c.Branch, c.Path, c.Turn).In(c.Space)); err != nil {
		s.warn(s.deps.Folders.Remove(c.Space, c.Key))
		return fmt.Errorf("branchout: set notice: %w", err)
	}
	return nil
}

func (s *branchOut) fail(
	c branchoutcutting.Cutting,
	cause error,
) error {
	reason := problem.Readable(cause)
	wanted := notice.Wanted{Branch: c.Branch, Repository: c.Repository}
	s.warn(s.deps.Notices.Set(c.Thread, notice.Failed(wanted, reason, c.Turn).In(c.Space)))
	var denied problem.Error
	if errors.As(cause, &denied) && denied.Kind == problem.KindNeedsApproval {
		return denied
	}
	return problem.Failed(reason)
}

func (s *branchOut) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("branchout: " + err.Error())
}

func (s *branchOut) Retry(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := branchoutcutting.DecodeCutValues(raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	return answer.ActionResult{}, s.schedule(call, values)
}
