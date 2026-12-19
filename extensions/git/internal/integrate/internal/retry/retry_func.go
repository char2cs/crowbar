package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type Func func(
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
)
