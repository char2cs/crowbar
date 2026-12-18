package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type operations struct {
	wit.Operations
	ledger lease.Ledger
}

func Wrap(
	inner wit.Operations,
	ledger lease.Ledger,
) (
	wrapped wit.Operations,
) {
	return operations{Operations: inner, ledger: ledger}
}

func (owned operations) Start(
	ctx context.Context,
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	result wit.Result[wit.OperationsOperation, wit.Error],
	err error,
) {
	result, err = owned.Operations.Start(ctx, kind, label, folder, thread)
	if err != nil || result.Failed {
		return result, err
	}
	started := &operation{OperationsOperation: result.Ok, ledger: owned.ledger}
	owned.ledger.Track(started)
	result.Ok = started
	return result, nil
}
