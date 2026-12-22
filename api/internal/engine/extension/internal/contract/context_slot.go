package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (c *Contract) Slot(
	call ContextCall,
) (
	built model.Context,
	err error,
) {
	return c.named(call, event.OriginKindEvent, slotOrigin, model.SlotHardStop)
}
