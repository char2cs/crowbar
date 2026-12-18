package move

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

func (m *Reparenter) Reparent(req ReparentRequest) (
	outcome plan.Outcome,
	err error,
) {
	err = m.Stoppable(req.Dir, "rebase --onto", "rebase", "--onto", req.NewTip, req.Base, req.Branch)
	if err == nil {
		return plan.Outcome{}, nil
	}
	if !errors.Is(err, fault.ErrConflict) {
		return plan.Outcome{}, fmt.Errorf("reparent: rebase onto: %w", err)
	}
	if abortErr := m.Abort(req.Dir); abortErr != nil {
		return plan.Outcome{}, fmt.Errorf("reparent: abort after conflict: %w", abortErr)
	}
	return plan.Outcome{ConflictsPending: true}, nil
}
