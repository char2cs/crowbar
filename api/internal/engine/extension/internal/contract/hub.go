package contract

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

const (
	originFailure = "contract: %s origin: %w"

	slotOrigin = "slot"
)

type hub struct {
	clock       scope.ContextClock
	ledger      keyed.Ledger
	leases      operation.Lease
	identifiers port.Identifiers
}

func (h *hub) build(
	call scope.ContextCall,
	source event.Origin,
	budget time.Duration,
) model.Context {
	return model.Context{
		HostID:          call.HostID,
		SpaceID:         call.SpaceID,
		SpaceRoot:       call.SpaceRoot,
		FolderID:        call.FolderID,
		FolderKey:       call.FolderKey,
		ThreadID:        call.ThreadID,
		Origin:          source,
		Deadline:        h.clock.Now().Add(budget),
		TraceID:         h.traceOf(call),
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

func (h *hub) traceOf(
	call scope.ContextCall,
) trace.ID {
	if call.TraceID != "" {
		return call.TraceID
	}
	return trace.ID(h.identifiers.New())
}

func (h *hub) Named(
	call scope.ContextCall,
	kind string,
	name string,
	budget time.Duration,
) (
	built model.Context,
	err error,
) {
	source, err := event.NewOrigin(kind, name)
	if err != nil {
		return model.Context{}, fmt.Errorf(originFailure, kind, err)
	}
	return h.build(call, source, budget), nil
}

func (h *hub) KeyedWrites(
	call idempotency.Key,
) keyed.Writer {
	return keyed.New(h.ledger, call)
}

func (h *hub) CallState(
	built model.Context,
) callstate.State {
	return callstate.New(h.leases, h.KeyedWrites(built.IdempotencyKey), built.Operation)
}

func (h *hub) PrepareState(
	built model.Context,
) callstate.State {
	return callstate.NewPrepare(h.leases, h.KeyedWrites(built.IdempotencyKey), built.Operation)
}
