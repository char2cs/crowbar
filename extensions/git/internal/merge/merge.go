package merge

import (
	"errors"
	"fmt"
	"strings"
)

func (m *Service) Merge(req Request) (
	outcome Outcome,
	err error,
) {
	err = m.apply(req)
	if errors.Is(err, ErrConflict) {
		m.abortConflict(req)
		return Outcome{ConflictsPending: true}, nil
	}
	if err != nil {
		return Outcome{}, fmt.Errorf("merge: run: %w", err)
	}
	result, err := m.run(req.ParentPath, "rev-parse", "HEAD")
	if err != nil {
		return Outcome{}, fmt.Errorf("merge: parent tip: %w", err)
	}
	return Outcome{ParentTip: strings.TrimSpace(result.Stdout)}, nil
}

func (m *Service) apply(req Request) error {
	switch req.Strategy {
	case StrategySquash:
		return m.mergeSquash(req.ParentPath, req.ChildBranch, req.Subject)
	case StrategyRebase:
		return m.rebaseThenFastForward(req)
	}
	return m.mergeCommit(req.ParentPath, req.ChildBranch)
}

func (m *Service) abortConflict(req Request) {
	dir := req.ParentPath
	if req.Strategy == StrategyRebase {
		dir = req.ChildPath
	}
	if err := m.abort(dir); err != nil {
		m.logger.Warn("merge: abort after conflict failed; worktree may be stuck: " + dir + ": " + err.Error())
	}
}
