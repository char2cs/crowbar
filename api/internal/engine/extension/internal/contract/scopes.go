package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func (h *hub) Action(
	call scope.ContextCall,
	source event.Origin,
) (
	built model.Context,
) {
	return h.build(call, source, ceiling.CallWallClock)
}

func (h *hub) Event(
	call scope.ContextCall,
	name string,
) (
	built model.Context,
	err error,
) {
	return h.Named(call, event.OriginKindEvent, name, ceiling.CallWallClock)
}

func (h *hub) Slot(
	call scope.ContextCall,
) (
	built model.Context,
	err error,
) {
	return h.Named(call, event.OriginKindEvent, slotOrigin, ceiling.SlotHardStop)
}

func (h *hub) Tool(
	call scope.ContextCall,
	provider string,
) (
	built model.Context,
	err error,
) {
	return h.Named(call, event.OriginKindAgent, provider, ceiling.CallWallClock)
}
