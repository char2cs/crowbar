package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func (h *hub) Action(
	call scope.ContextCall,
	source origin.Origin,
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
	return h.Named(call, origin.KindEvent, name, ceiling.CallWallClock)
}

func (h *hub) Slot(
	call scope.ContextCall,
) (
	built model.Context,
	err error,
) {
	return h.Named(call, origin.KindEvent, slotOrigin, ceiling.SlotHardStop)
}

func (h *hub) Tool(
	call scope.ContextCall,
	provider string,
) (
	built model.Context,
	err error,
) {
	return h.Named(call, origin.KindAgent, provider, ceiling.CallWallClock)
}
