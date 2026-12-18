package repo

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

type Merging interface {
	Merge(req plan.Request) (
		outcome plan.Outcome,
		err error,
	)
	Reparent(req move.ReparentRequest) (
		outcome plan.Outcome,
		err error,
	)
	Commit(req save.CommitRequest) error
}
