package join

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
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

type Session interface {
	Run(
		dir string,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Require(
		op string,
		dir string,
		args ...string,
	) error
	Exists(path string) bool
	GitDir(dir string) string
	Abort(dir string) error
}

type merger struct {
	session Session
	leaver  settle.Leaver
	logger  dep.Logger
}

func New(
	session Session,
	leaver settle.Leaver,
	logger dep.Logger,
) Merger {
	return merger{session: session, leaver: leaver, logger: logger}
}
