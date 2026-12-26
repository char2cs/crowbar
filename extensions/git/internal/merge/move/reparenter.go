package move

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type Reparenter interface {
	Reparent(req ReparentRequest) (
		outcome plan.Outcome,
		err error,
	)
}
