package merge

import (
	"errors"
	"fmt"
)

func (m *Service) Reparent(req ReparentRequest) (
	outcome Outcome,
	err error,
) {
	err = m.stoppable(req.Dir, "rebase --onto", "rebase", "--onto", req.NewTip, req.Base, req.Branch)
	if err == nil {
		return Outcome{}, nil
	}
	if !errors.Is(err, ErrConflict) {
		return Outcome{}, fmt.Errorf("reparent: rebase onto: %w", err)
	}
	if abortErr := m.abort(req.Dir); abortErr != nil {
		return Outcome{}, fmt.Errorf("reparent: abort after conflict: %w", abortErr)
	}
	return Outcome{ConflictsPending: true}, nil
}
