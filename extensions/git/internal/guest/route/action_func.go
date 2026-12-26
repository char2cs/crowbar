package route

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type ActionFunc func(
	call invocation.Call,
	values string,
) (answer.ActionResult, error)
