package join

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
)

type Merger interface {
	Merge(req plan.Request) (
		outcome plan.Outcome,
		err error,
	)
}

func New(
	session Session,
	leaver settle.Leaver,
	logger dep.Logger,
) Merger {
	return joiner{session: session, leaver: leaver, logger: logger}
}
