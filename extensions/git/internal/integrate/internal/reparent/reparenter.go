package reparent

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Reparenter interface {
	Reparent(req Request) (
		result Result,
		err error,
	)
	ReparentAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}

type reparenter struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) Reparenter {
	return &reparenter{session: session}
}
