package contract

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const interopSegment = "/interop-"

func (c *Contract) Serve(
	caller model.Context,
	consumer extension.ID,
	ordinal int,
	chain ContextChain,
) (
	built model.Context,
	next ContextChain,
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
