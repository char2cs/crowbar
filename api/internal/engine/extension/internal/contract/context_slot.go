package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (c *Contract) Slot(
	call ContextCall,
) (
	built model.Context,
	err error,
) {
	return c.named(call, domain.OriginKindEvent, slotOrigin, model.SlotHardStop)
}
