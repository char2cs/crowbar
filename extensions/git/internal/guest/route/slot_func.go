package route

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

type SlotFunc func(call invocation.Call) ([]slot.Item, error)
