package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (c *Contract) Action(
	call ContextCall,
	origin origin.Origin,
) (
	built model.Context,
) {
	return c.build(call, origin, model.CallWallClock)
}
