package contract

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	originFailure = "contract: %s origin: %w"

	slotOrigin = "slot"
)

type Contract struct {
	clock  scope.ContextClock
	ledger keyed.Ledger
}

func New(
	clock scope.ContextClock,
	ledger keyed.Ledger,
) *Contract {
	return &Contract{clock: clock, ledger: ledger}
}

func (c *Contract) build(
	call scope.ContextCall,
	origin origin.Origin,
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

func (c *Contract) named(
	call scope.ContextCall,
	kind string,
	name string,
	budget time.Duration,
) (
	built model.Context,
	err error,
) {
	origin, err := origin.New(kind, name)
	if err != nil {
		return model.Context{}, fmt.Errorf(originFailure, kind, err)
	}
	return c.build(call, origin, budget), nil
}

func (c *Contract) KeyedWrites(
	call idempotency.Key,
) *keyed.Writes {
	return keyed.New(c.ledger, call)
}

func (c *Contract) callState(
	built model.Context,
) *callstate.CallState {
	return callstate.New(c.KeyedWrites(built.IdempotencyKey), built.Operation)
}

func (c *Contract) prepareState(
	built model.Context,
) *callstate.CallState {
	return callstate.NewPrepare(c.KeyedWrites(built.IdempotencyKey), built.Operation)
}
