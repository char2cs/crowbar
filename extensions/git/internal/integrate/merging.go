package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type Merging interface {
	Merge(req merge.Request) (
		outcome merge.Outcome,
		err error,
	)
	Reparent(req merge.ReparentRequest) (
		outcome merge.Outcome,
		err error,
	)
	Commit(req merge.CommitRequest) error
}
