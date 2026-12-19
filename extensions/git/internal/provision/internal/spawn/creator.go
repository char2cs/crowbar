package spawn

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type Creator interface {
	NewThread(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}
