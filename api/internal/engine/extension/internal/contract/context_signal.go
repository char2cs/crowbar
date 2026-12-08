package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (c *Contract) Signal(
	call ContextCall,
	name string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, domain.OriginKindEvent, name, model.CallWallClock)
}
