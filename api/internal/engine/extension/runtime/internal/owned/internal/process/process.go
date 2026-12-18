package process

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type process struct {
	wit.Process
	ledger lease.Ledger
}

func Wrap(
	inner wit.Process,
	ledger lease.Ledger,
) (
	wrapped wit.Process,
) {
	return process{Process: inner, ledger: ledger}
}

func (owned process) Run(
	ctx context.Context,
	cmd wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	result, err = owned.Process.Run(ctx, cmd)
	if err != nil || result.Failed {
		return result, err
	}
	started := &child{ProcessChild: result.Ok, ledger: owned.ledger}
	owned.ledger.Track(started)
	result.Ok = started
	return result, nil
}
