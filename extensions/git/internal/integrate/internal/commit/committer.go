package commit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Committer interface {
	Commit(req Request) error
	CommitAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}

type committer struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) Committer {
	return &committer{session: session}
}
