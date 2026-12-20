package move

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
)

type Reparenter interface {
	Reparent(req ReparentRequest) (
		outcome plan.Outcome,
		err error,
	)
}

func New(
	leaver settle.Leaver,
	aborter Aborter,
) Reparenter {
	return mover{leaver: leaver, aborter: aborter}
}
