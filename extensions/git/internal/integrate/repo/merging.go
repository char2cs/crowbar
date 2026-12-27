package repo

import (
	move "github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"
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
	Stage(
		dir string,
		paths []string,
	) error
	Commit(req save.CommitRequest) error
}
