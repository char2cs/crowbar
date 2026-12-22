package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (c *Contract) Tool(
	call ContextCall,
	provider string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, event.OriginKindAgent, provider, model.CallWallClock)
}
