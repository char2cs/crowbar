package route

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type EventFunc func(
	call invocation.Call,
	event invocation.Event,
) error
