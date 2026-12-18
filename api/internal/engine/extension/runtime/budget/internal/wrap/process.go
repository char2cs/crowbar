package wrap

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetProcess struct {
	wit.Process
	budget block.Suspender
}

func (process budgetProcess) Run(
	ctx context.Context,
	cmd wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	resume := process.budget.Suspend(block.ProcessRun)
	result, err = process.Process.Run(ctx, cmd)
	resume()
	if err != nil || result.Failed {
		return result, err
	}
	result.Ok = budgetChild{ProcessChild: result.Ok, budget: process.budget}
	return result, nil
}
