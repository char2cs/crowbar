package scope

import (
	"fmt"
	"strconv"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	originFailure = "contract: %s origin: %w"

	slotOrigin = "slot"

	MigrateOrigin = "migrate"
)

type Builder interface {
	Migrate(
		key domain.IdempotencyKey,
	) (
		built model.Context,
		err error,
	)
	Action(
		call Call,
		origin domain.Origin,
	) (
		built model.Context,
	)
	Event(
		call Call,
		name string,
	) (
		built model.Context,
		err error,
	)
	Serve(
		caller model.Context,
		consumer domain.ExtensionID,
		ordinal int,
		chain Chain,
	) (
		built model.Context,
		next Chain,
		err error,
	)
	Signal(
		call Call,
		name string,
	) (
		built model.Context,
		err error,
	)
	Slot(
		call Call,
	) (
		built model.Context,
		err error,
	)
	Timer(
		call Call,
		timerID string,
	) (
		built model.Context,
		err error,
	)
	Tool(
		call Call,
		provider string,
	) (
		built model.Context,
		err error,
	)
}
type builder struct {
	clock Clock
}

func New(
	clock Clock,
) Builder {
	return &builder{clock: clock}
}

func (c *builder) build(
	call Call,
	origin domain.Origin,
	budget time.Duration,
) model.Context {
	return model.Context{
		HostID:          call.HostID,
		SpaceID:         call.SpaceID,
		SpaceRoot:       call.SpaceRoot,
		FolderID:        call.FolderID,
		FolderKey:       call.FolderKey,
		ThreadID:        call.ThreadID,
		Origin:          origin,
		Deadline:        c.clock.Now().Add(budget),
		TraceID:         call.TraceID,
		IdempotencyKey:  call.IdempotencyKey,
		Params:          call.Params,
		PendingThreadID: call.PendingThreadID,
		RetryState:      call.RetryState,
		Consent:         call.Consent,
		OwnedFolder:     call.OwnedFolder,
		Cwd:             call.Cwd,
		RetryOf:         call.RetryOf,
		Operation:       call.Operation,
	}
}

func (c *builder) Migrate(
	key domain.IdempotencyKey,
) (
	built model.Context,
	err error,
) {
	return c.named(Call{IdempotencyKey: key}, domain.OriginKindEvent, MigrateOrigin, ceiling.MigrateWallClock)
}

func (c *builder) named(
	call Call,
	kind string,
	name string,
	budget time.Duration,
) (
	built model.Context,
	err error,
) {
	origin, err := domain.NewOrigin(kind, name)
	if err != nil {
		return model.Context{}, fmt.Errorf(originFailure, kind, err)
	}
	return c.build(call, origin, budget), nil
}

func (c *builder) Action(
	call Call,
	origin domain.Origin,
) (
	built model.Context,
) {
	return c.build(call, origin, ceiling.CallWallClock)
}

func (c *builder) Event(
	call Call,
	name string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, domain.OriginKindEvent, name, ceiling.CallWallClock)
}

const interopSegment = "/interop-"

func (c *builder) Serve(
	caller model.Context,
	consumer domain.ExtensionID,
	ordinal int,
	chain Chain,
) (
	built model.Context,
	next Chain,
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
		IdempotencyKey: domain.IdempotencyKey(caller.IdempotencyKey.String() + interopSegment + strconv.Itoa(ordinal)),
	}, next, nil
}

func (c *builder) Signal(
	call Call,
	name string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, domain.OriginKindEvent, name, ceiling.CallWallClock)
}

func (c *builder) Slot(
	call Call,
) (
	built model.Context,
	err error,
) {
	return c.named(call, domain.OriginKindEvent, slotOrigin, ceiling.SlotHardStop)
}

const timerPrefix = "timer:"

func (c *builder) Timer(
	call Call,
	timerID string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, domain.OriginKindEvent, timerPrefix+timerID, ceiling.CallWallClock)
}

func (c *builder) Tool(
	call Call,
	provider string,
) (
	built model.Context,
	err error,
) {
	return c.named(call, domain.OriginKindAgent, provider, ceiling.CallWallClock)
}
