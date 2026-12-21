package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type operations struct {
	witoperations.Host
	ledger lease.Ledger
}

func Wrap(
	inner witoperations.Host,
	ledger lease.Ledger,
) (
	wrapped witoperations.Host,
) {
	return operations{Host: inner, ledger: ledger}
}

func (owned operations) Start(
	ctx context.Context,
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	result witabi.Result[witoperations.Operation, wittypes.Error],
	err error,
) {
	result, err = owned.Host.Start(ctx, kind, label, folder, thread)
	if err != nil || result.Failed {
		return result, err
	}
	started := &operation{Operation: result.Ok, ledger: owned.ledger}
	owned.ledger.Track(started)
	result.Ok = started
	return result, nil
}
