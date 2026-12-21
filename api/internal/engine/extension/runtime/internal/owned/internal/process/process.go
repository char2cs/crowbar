package process

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type process struct {
	witprocess.Host
	ledger lease.Ledger
}

func Wrap(
	inner witprocess.Host,
	ledger lease.Ledger,
) (
	wrapped witprocess.Host,
) {
	return process{Host: inner, ledger: ledger}
}

func (owned process) Run(
	ctx context.Context,
	cmd witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	result, err = owned.Host.Run(ctx, cmd)
	if err != nil || result.Failed {
		return result, err
	}
	started := &child{Child: result.Ok, ledger: owned.ledger}
	owned.ledger.Track(started)
	result.Ok = started
	return result, nil
}
