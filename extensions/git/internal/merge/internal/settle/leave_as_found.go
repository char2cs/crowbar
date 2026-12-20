package settle

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
)

func (m settler) Stoppable(
	dir string,
	op string,
	args ...string,
) error {
	before := m.snapshot(dir)
	result, err := m.session.Run(dir, args...)
	if err != nil {
		return m.leaveAsFound(dir, before, err, nil)
	}
	return m.settle(dir, before, op, result)
}

func (m settler) settle(
	dir string,
	before worktreeState,
	op string,
	result cli.Result,
) error {
	base := cli.RequireSuccess(op, result)
	if base == nil {
		return nil
	}
	sentinel := fault.MatchRules(result.ExitCode, result.Stderr+result.Stdout)
	return m.leaveAsFound(dir, before, base, sentinel)
}

func (m settler) leaveAsFound(
	dir string,
	before worktreeState,
	base error,
	sentinel error,
) error {
	after := m.snapshot(dir)
	failed := base
	if sentinel != nil && !errors.Is(sentinel, fault.ErrConflict) {
		failed = fmt.Errorf("%w: %w", sentinel, base)
	}
	if err := errors.Join(before.err, after.err); err != nil {
		return fmt.Errorf("%w; reading the index: %w", failed, err)
	}
	if after.Unmerged && !before.Unmerged {
		return fmt.Errorf("%w: %w", fault.ErrConflict, base)
	}
	if !after.startedSince(before) {
		return failed
	}
	if err := m.session.Abort(dir); err != nil {
		return fmt.Errorf("%w; restoring the worktree: %w", failed, err)
	}
	return failed
}

func New(session Session) Leaver {
	return settler{session: session}
}
