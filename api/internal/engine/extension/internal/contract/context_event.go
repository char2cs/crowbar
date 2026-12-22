package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (c *Contract) Event(
	call ContextCall,
	name string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, origin.OriginKindEvent, name, model.CallWallClock)
}
