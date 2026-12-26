package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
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
