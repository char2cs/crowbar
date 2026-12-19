package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type RetryFunc func(
	call guest.Call,
	values string,
) (
	result guest.ActionResult,
	err error,
)
