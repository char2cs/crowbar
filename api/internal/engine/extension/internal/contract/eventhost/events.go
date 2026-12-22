package eventhost

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	witevents "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/events"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	undeclared  = "event %s is not declared"
	reserved    = "event %s is reserved by the engine"
	rateLimited = "rate"
)

type events struct {
	owner   extension.ID
	schemas EventsSchemas
	emitter signal.Emitter
	atomic  EmitAtomic
	clock   scope.ContextClock
	rate    eventsRate
}

func New(
	owner extension.ID,
	schemas EventsSchemas,
	emitter signal.Emitter,
	atomic EmitAtomic,
	clock scope.ContextClock,
) witevents.Host {
	return &events{owner: owner, schemas: schemas, emitter: emitter, atomic: atomic, clock: clock}
}

func (e *events) Emit(
	ctx context.Context,
	name string,
	payload string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.SettledUnit(e.emit(ctx, name, payload)), nil
}

func (e *events) emit(
	ctx context.Context,
	name string,
	payload string,
) (
	err error,
) {
	built, inCall := bound.Bound(ctx)
	if !inCall {
		return fault.Failed{Reason: bound.NoCallContext}
	}
	if event.Name(name).IsEngine() {
		return verdict.Denied{Denial: verdict.Refuse(fmt.Sprintf(reserved, name))}
	}
	schema, declared := e.schemas.Schema(e.owner, name)
	if !declared {
		return verdict.Denied{Denial: verdict.Refuse(fmt.Sprintf(undeclared, name))}
	}
	if err = checkPayload(schema, []byte(payload)); err != nil {
		return err
	}
	if !e.rate.allow(e.clock.Now()) {
		return fault.Unavailable{Reason: rateLimited}
	}
	fact := event.Fact{
		ID:      uuid.NewString(),
		Name:    event.Name(name),
		Target:  e.owner.String(),
		Space:   built.SpaceID,
		Payload: json.RawMessage(payload),
		Trace:   built.TraceID,
		Source:  e.owner.String(),
	}
	return e.atomic.Atomically(ctx, func(native any) error {
		return e.emitter.Emit(ctx, native, fact)
	})
}
