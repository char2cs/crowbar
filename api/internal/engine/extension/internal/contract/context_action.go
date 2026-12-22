package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (c *Contract) Action(
	call ContextCall,
	origin event.Origin,
) (
	built model.Context,
) {
	return c.build(call, origin, model.CallWallClock)
}
