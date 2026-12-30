package route

import (
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

type SlotFunc func(call invocation.Call) ([]slot.Item, error)
