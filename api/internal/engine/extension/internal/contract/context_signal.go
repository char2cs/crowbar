package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (c *Contract) Signal(
	call ContextCall,
	name string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, event.OriginKindEvent, name, model.CallWallClock)
}
