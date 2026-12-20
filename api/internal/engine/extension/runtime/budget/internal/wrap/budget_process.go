package wrap

import (
	"context"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetProcess struct {
	witprocess.Host
	budget block.Suspender
}

func (process budgetProcess) Run(
	ctx context.Context,
	cmd witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	resume := process.budget.Suspend(block.ProcessRun)
	result, err = process.Host.Run(ctx, cmd)
	resume()
	if err != nil || result.Failed {
		return result, err
	}
	result.Ok = budgetChild{Child: result.Ok, budget: process.budget}
	return result, nil
}
