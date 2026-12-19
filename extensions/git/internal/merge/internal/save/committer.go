package save

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Committer interface {
	Commit(req CommitRequest) error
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
}

type committer struct {
	session Session
}

func New(session Session) Committer {
	return committer{session: session}
}
