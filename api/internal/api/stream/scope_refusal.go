package stream

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Refusal(
	scope string,
	err error,
) (
	frame event.Frame,
) {
	p := problem.Of(err)
	return event.Closed(scope, event.ReasonRefused, &p)
}
