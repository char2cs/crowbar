package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func (c *Contract) Slot(
	call ContextCall,
) (
	built model.Context,
	err error,
) {
	return c.named(call, origin.KindEvent, slotOrigin, ceiling.SlotHardStop)
}
