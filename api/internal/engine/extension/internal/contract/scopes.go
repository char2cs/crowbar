package contract

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func (h *hub) Action(
	call scope.ContextCall,
	origin origin.Origin,
) (
	built model.Context,
) {
	return h.build(call, origin, ceiling.CallWallClock)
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

const interopSegment = "/interop-"

func (h *hub) Serve(
	caller model.Context,
	consumer extension.ID,
	ordinal int,
	chain bound.ContextChain,
) (
	built model.Context,
	next bound.ContextChain,
	err error,
) {
	next, err = chain.Descend(consumer)
	if err != nil {
		return model.Context{}, chain, err
	}
	return model.Context{
		HostID:         caller.HostID,
		SpaceID:        caller.SpaceID,
		SpaceRoot:      caller.SpaceRoot,
		Origin:         caller.Origin,
		Caller:         consumer,
		Deadline:       caller.Deadline,
		TraceID:        caller.TraceID,
		IdempotencyKey: idempotency.Key(caller.IdempotencyKey.String() + interopSegment + strconv.Itoa(ordinal)),
	}, next, nil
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
