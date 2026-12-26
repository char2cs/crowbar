package join

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type Merger interface {
	Merge(req plan.Request) (
		outcome plan.Outcome,
		err error,
	)
}
