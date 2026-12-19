package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Retrier interface {
	Retry(req Request) error
	RetryAction(
		call invocation.Call,
		values string,
	) (
		result answer.ActionResult,
		err error,
	)
}

type retrier struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) Retrier {
	return &retrier{session: session}
}
