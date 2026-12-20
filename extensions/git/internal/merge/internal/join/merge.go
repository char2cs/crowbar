package join

import (
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

func (m joiner) Merge(req plan.Request) (
	outcome plan.Outcome,
	err error,
) {
	err = m.apply(req)
	if errors.Is(err, fault.ErrConflict) {
		m.abortConflict(req)
		return plan.Outcome{ConflictsPending: true}, nil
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
	case plan.StrategySquash:
		return m.mergeSquash(req.ParentPath, req.ChildBranch, req.Subject)
	case plan.StrategyRebase:
		return m.rebaseThenFastForward(req)
	}
	return m.mergeCommit(req.ParentPath, req.ChildBranch)
}

func (m joiner) abortConflict(req plan.Request) {
	dir := req.ParentPath
	if req.Strategy == plan.StrategyRebase {
		dir = req.ChildPath
	}
	if err := m.session.Abort(dir); err != nil {
		m.logger.Warn("merge: abort after conflict failed; worktree may be stuck: " + dir + ": " + err.Error())
	}
}
