package retry

import (
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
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
