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

type Aborter interface {
	Abort(dir string) error
}

type reparenter struct {
	leaver  settle.Leaver
	aborter Aborter
}

func New(
	leaver settle.Leaver,
	aborter Aborter,
) Reparenter {
	return reparenter{leaver: leaver, aborter: aborter}
}
