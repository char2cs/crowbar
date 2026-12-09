package merge

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	noCommitsMessage  = "the parent branch has no commits yet: commit to it first, then merge again"
	stagedMessage     = "the parent worktree has staged changes: commit or unstage them, then merge again"
	squashMsgMessage  = "the parent worktree has a squash merge pending: commit or reset it, then merge again"
	squashMessageFile = "SQUASH_MSG"
)

func (m *Service) mergeSquash(
	dir string,
	branch string,
	subject string,
) error {
	if err := m.refuseUnsettledParent(dir); err != nil {
		return err
	}
	if err := m.stoppable(dir, "merge --squash", "merge", "--squash", "--", branch); err != nil {
		return err
	}
	result, err := m.run(dir, "commit", "-m", subject)
	if err != nil {
		return err
	}
	err = classify("merge squash commit", result)
	if err == nil {
		return nil
	}
	if resetErr := m.require("reset --merge", dir, "reset", "--merge"); resetErr != nil {
		return fmt.Errorf("%w; restoring the worktree: %w", err, resetErr)
	}
	if errors.Is(err, ErrNothingToCommit) {
		return nil
	}
	return err
}

func (m *Service) refuseUnsettledParent(dir string) error {
	staged, err := m.run(dir, "diff-index", "--cached", "--quiet", "HEAD")
	if err != nil {
		return err
	}
	if staged.ExitCode > exitFailure {
		return m.refuseUnbornOrFail(dir, staged)
	}
	if staged.ExitCode == exitFailure {
		return refusal(stagedMessage)
	}
	if m.exists(filepath.Join(m.gitDir(dir), squashMessageFile)) {
		return refusal(squashMsgMessage)
	}
	return nil
}

func (m *Service) refuseUnbornOrFail(
	dir string,
	staged cli.Result,
) error {
	head, err := m.run(dir, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil {
		return err
	}
	if head.ExitCode != 0 {
		return refusal(noCommitsMessage)
	}
	return cli.RequireSuccess("diff-index --cached", staged)
}
