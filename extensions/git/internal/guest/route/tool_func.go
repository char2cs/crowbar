package route

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type ToolFunc func(
	call invocation.Call,
	args string,
) (answer.ToolOutcome, error)
