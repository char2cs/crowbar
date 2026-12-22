package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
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
	return c.named(call, origin.OriginKindEvent, timerPrefix+timerID, model.CallWallClock)
}
