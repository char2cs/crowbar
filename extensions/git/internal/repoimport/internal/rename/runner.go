package rename

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type Runner interface {
	Rename(
		space string,
		key string,
		name string,
	) error
	RenameAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}
