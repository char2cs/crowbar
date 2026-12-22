package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const timerPrefix = "timer:"

func (c *Contract) Timer(
	call ContextCall,
	timerID string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, event.OriginKindEvent, timerPrefix+timerID, model.CallWallClock)
}
