package route

import (
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

type EventFunc func(
	call invocation.Call,
	event invocation.Event,
) error
