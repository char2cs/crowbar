package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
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
	return c.named(call, domain.OriginKindEvent, timerPrefix+timerID, model.CallWallClock)
}
