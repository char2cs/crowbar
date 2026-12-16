package contract

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	undeclared  = "event %s is not declared"
	rateLimited = "rate"
)

type EmitAtomic interface {
	Atomically(
		ctx context.Context,
		fn func(native any) error,
	) error
}

type Events struct {
	owner   domain.ExtensionID
	schemas EventsSchemas
	emitter port.Emitter
	atomic  EmitAtomic
	clock   ContextClock
	rate    eventsRate
}

func NewEvents(
	owner domain.ExtensionID,
	schemas EventsSchemas,
	emitter port.Emitter,
	atomic EmitAtomic,
	clock ContextClock,
) *Events {
	return &Events{owner: owner, schemas: schemas, emitter: emitter, atomic: atomic, clock: clock}
}

func (e *Events) Emit(
	ctx context.Context,
	name string,
	payload string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return settledUnit(e.emit(ctx, name, payload)), nil
}

func (e *Events) emit(
	ctx context.Context,
	name string,
	payload string,
) (
	err error,
) {
	built, bound := Bound(ctx)
	if !bound {
		return model.Failed{Reason: noCallContext}
	}
	schema, declared := e.schemas.Schema(e.owner, name)
	if !declared {
		return model.Denied{Denial: model.Refused{Reason: fmt.Sprintf(undeclared, name)}}
	}
	if err = checkPayload(schema, []byte(payload)); err != nil {
		return err
	}
	if !e.rate.allow(e.clock.Now()) {
		return model.Unavailable{Reason: rateLimited}
	}
	fact := event.Fact{
		Name:    event.Name(name),
		Space:   built.SpaceID,
		Payload: json.RawMessage(payload),
		Trace:   built.TraceID,
		Source:  e.owner.String(),
	}
	return e.atomic.Atomically(ctx, func(native any) error {
		return e.emitter.Emit(ctx, native, fact)
	})
}
