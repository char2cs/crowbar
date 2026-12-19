package join

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
)

const (
	noCommitsMessage  = "the parent branch has no commits yet: commit to it first, then merge again"
	stagedMessage     = "the parent worktree has staged changes: commit or unstage them, then merge again"
	squashMsgMessage  = "the parent worktree has a squash merge pending: commit or reset it, then merge again"
	squashMessageFile = "SQUASH_MSG"
)

func (m merger) mergeSquash(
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
		return fmt.Errorf("%w; restoring the worktree: %w", err, resetErr)
	}
	if errors.Is(err, fault.ErrNothingToCommit) {
		return nil
	}
	return err
}

func (m merger) refuseUnsettledParent(dir string) error {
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

func (m merger) refuseUnbornOrFail(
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
