package preview

import (
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

type Slotter interface {
	Slot(call invocation.Call) (
		items []slot.Item,
		err error,
	)
}
