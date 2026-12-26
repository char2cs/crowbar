package move

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

func (m mover) Reparent(req ReparentRequest) (
	outcome plan.Outcome,
	err error,
) {
	err = m.leaver.Stoppable(req.Dir, "rebase --onto", "rebase", "--onto", req.NewTip, req.Base, req.Branch)
	if err == nil {
		return plan.Outcome{}, nil
	}
	if !errors.Is(err, fault.ErrConflict) {
		return plan.Outcome{}, fmt.Errorf("reparent: rebase onto: %w", err)
	}
	if abortErr := m.aborter.Abort(req.Dir); abortErr != nil {
		return plan.Outcome{}, fmt.Errorf("reparent: abort after conflict: %w", abortErr)
	}
	return plan.Outcome{ConflictsPending: true}, nil
}

func New(
	leaver settle.Leaver,
	aborter Aborter,
) Reparenter {
	return mover{leaver: leaver, aborter: aborter}
}
