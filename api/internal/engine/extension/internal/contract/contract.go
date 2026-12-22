package contract

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	originFailure = "contract: %s origin: %w"

	slotOrigin = "slot"
)

type Contract struct {
	clock  ContextClock
	ledger KeyedLedger
}

func New(
	clock ContextClock,
	ledger KeyedLedger,
) *Contract {
	return &Contract{clock: clock, ledger: ledger}
}

func (c *Contract) build(
	call ContextCall,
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
	call ContextCall,
	kind string,
	name string,
	budget time.Duration,
) (
	built model.Context,
	err error,
) {
	origin, err := origin.NewOrigin(kind, name)
	if err != nil {
		return model.Context{}, fmt.Errorf(originFailure, kind, err)
	}
	return c.build(call, origin, budget), nil
}
