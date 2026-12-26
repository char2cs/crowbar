package subscription

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Refusal(
	scope string,
	err error,
) (
	frame wire.Frame,
) {
	p := problem.Of(err)
	return wire.Closed(scope, wire.ReasonRefused, &p)
}
