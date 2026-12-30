package route

import (
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

type ServeFunc func(
	call invocation.Call,
	args string,
) (string, error)
