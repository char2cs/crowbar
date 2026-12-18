package eventhost

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	undeclared  = "event %s is not declared"
	rateLimited = "rate"
)

type Events interface {
	Emit(
		ctx context.Context,
		name string,
		payload string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
}
type events struct {
	owner   domain.ExtensionID
	schemas Schemas
	emitter port.Emitter
	atomic  EmitAtomic
	clock   scope.Clock
	rate    eventsRate
}

func New(
	owner domain.ExtensionID,
	schemas Schemas,
	emitter port.Emitter,
	atomic EmitAtomic,
	clock scope.Clock,
) Events {
	return &events{owner: owner, schemas: schemas, emitter: emitter, atomic: atomic, clock: clock}
}

func (e *events) Emit(
	ctx context.Context,
	name string,
	payload string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.SettledUnit(e.emit(ctx, name, payload)), nil
}

func (e *events) emit(
	ctx context.Context,
	name string,
	payload string,
) (
	err error,
) {
	built, err := bound.Required(ctx)
	if err != nil {
		return err
	}
	schema, declared := e.schemas.Schema(e.owner, name)
	if !declared {
		return verdict.Denied{Denial: verdict.Refused{Reason: fmt.Sprintf(undeclared, name)}}
	}
	if err = checkPayload(schema, []byte(payload)); err != nil {
		return err
	}
	if !e.rate.allow(e.clock.Now()) {
		return fault.Unavailable{Reason: rateLimited}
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
