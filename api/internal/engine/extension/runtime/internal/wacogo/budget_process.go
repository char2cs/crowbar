package wacogo

import "context"

type budgetProcess struct {
	Process
	budget *Budget
}

func (process budgetProcess) Run(
	ctx context.Context,
	cmd ProcessCommand,
) (
	result Result[ProcessChild, Error],
	err error,
) {
	resume := process.budget.Suspend(importProcessRun)
	result, err = process.Process.Run(ctx, cmd)
	resume()
	if err != nil || result.Failed {
		return result, err
	}
	result.Ok = budgetChild{ProcessChild: result.Ok, budget: process.budget}
	return result, nil
}
