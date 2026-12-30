package provision

import (
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/route"
)

type Service interface {
	Actions() map[string]route.ActionFunc
	Slots() map[string]route.SlotFunc
	Retry(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}
