package join

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type joiner struct {
	session Session
	leaver  settle.Leaver
	logger  dep.Logger
}

func (m joiner) Merge(req plan.Request) (
	outcome plan.Outcome,
	err error,
) {
	err = m.apply(req)
	if errors.Is(err, fault.ErrConflict) {
		files := m.conflicting(req)
		stuck := !m.abortConflict(req)
		return plan.Outcome{ConflictsPending: true, ConflictFiles: files, Stuck: stuck}, nil
	}
	if errors.Is(err, fault.ErrNothingToCommit) {
		return plan.Outcome{}, nil
	}
	if err != nil {
		return plan.Outcome{}, fmt.Errorf("merge: run: %w", err)
	}
	result, err := m.session.Run(req.ParentPath, "rev-parse", "HEAD")
	if err != nil {
		return plan.Outcome{}, fmt.Errorf("merge: parent tip: %w", err)
	}
	return plan.Outcome{ParentTip: strings.TrimSpace(result.Stdout)}, nil
}

func (m joiner) apply(req plan.Request) error {
	switch req.Strategy {
	case plan.StrategyMerge:
	case plan.StrategySquash:
		return m.mergeSquash(req.ParentPath, req.ChildBranch, req.Subject)
	case plan.StrategyRebase:
		return m.rebaseThenFastForward(req)
	}
	return m.mergeCommit(req.ParentPath, req.ChildBranch)
}

func (m joiner) conflicting(req plan.Request) int {
	result, err := m.session.Run(conflictDir(req), "diff", "--name-only", "--diff-filter=U", "-z")
	if err != nil {
		m.logger.Warn("merge: count conflicting files (continuing): " + err.Error())
		return 0
	}
	return strings.Count(result.Stdout, "\x00")
}

func conflictDir(req plan.Request) string {
	if req.Strategy == plan.StrategyRebase {
		return req.ChildPath
	}
	return req.ParentPath
}

func (m joiner) abortConflict(req plan.Request) (undone bool) {
	dir := conflictDir(req)
	if err := m.session.Abort(dir); err != nil {
		m.logger.Warn("merge: abort after conflict failed; worktree may be stuck: " + dir + ": " + err.Error())
		return false
	}
	return true
}

func (m joiner) mergeCommit(
	dir string,
	branch string,
) error {
	return m.leaver.Stoppable(dir, "merge --no-ff", "merge", "--no-ff", "--no-edit", "--", branch)
}

func (m joiner) rebaseThenFastForward(req plan.Request) error {
	if err := m.leaver.Stoppable(req.ChildPath, "rebase", "rebase", req.ParentBranch); err != nil {
		return err
	}
	result, err := m.session.Run(req.ParentPath, "merge", "--ff-only", "--", req.ChildBranch)
	if err != nil {
		return err
	}
	return fault.Classify("merge --ff-only", result)
}

const (
	noCommitsMessage  = "the parent branch has no commits yet: commit to it first, then merge again"
	stagedMessage     = "the parent worktree has staged changes: commit or unstage them, then merge again"
	squashMsgMessage  = "the parent worktree has a squash merge pending: commit or reset it, then merge again"
	squashMessageFile = "SQUASH_MSG"
)

func (m joiner) mergeSquash(
	dir string,
	branch string,
	subject string,
) error {
	if err := m.refuseUnsettledParent(dir); err != nil {
		return err
	}
	if err := m.leaver.Stoppable(dir, "merge --squash", "merge", "--squash", "--", branch); err != nil {
		return err
	}
	result, err := m.session.Run(dir, "commit", "-m", subject)
	if err != nil {
		return err
	}
	err = fault.Classify("merge squash commit", result)
	if err == nil {
		return nil
	}
	if resetErr := m.session.Require("reset --merge", dir, "reset", "--merge"); resetErr != nil {
		return restoreFailure(err, resetErr)
	}
	return err
}

func restoreFailure(
	cause error,
	resetErr error,
) error {
	if errors.Is(cause, fault.ErrNothingToCommit) {
		return fmt.Errorf("merge squash: restoring the worktree: %w", resetErr)
	}
	return fmt.Errorf("%w; restoring the worktree: %w", cause, resetErr)
}

func (m joiner) refuseUnsettledParent(dir string) error {
	staged, err := m.session.Run(dir, "diff-index", "--cached", "--quiet", "HEAD")
	if err != nil {
		return err
	}
	if staged.ExitCode > fault.ExitFailure {
		return m.refuseUnbornOrFail(dir, staged)
	}
	if staged.ExitCode == fault.ExitFailure {
		return fault.Refusal(stagedMessage)
	}
	if m.session.Exists(filepath.Join(m.session.GitDir(dir), squashMessageFile)) {
		return fault.Refusal(squashMsgMessage)
	}
	return nil
}

func (m joiner) refuseUnbornOrFail(
	dir string,
	staged cli.Result,
) error {
	head, err := m.session.Run(dir, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil {
		return err
	}
	if head.ExitCode != 0 {
		return fault.Refusal(noCommitsMessage)
	}
	return cli.RequireSuccess("diff-index --cached", staged)
}

func New(
	session Session,
	leaver settle.Leaver,
	logger dep.Logger,
) Merger {
	return joiner{session: session, leaver: leaver, logger: logger}
}
