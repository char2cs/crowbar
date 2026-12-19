package combine

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Merger interface {
	Merge(req MergeRequest) (
		result MergeResult,
		err error,
	)
	MergeAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}

type merger struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) Merger {
	return &merger{session: session}
}
