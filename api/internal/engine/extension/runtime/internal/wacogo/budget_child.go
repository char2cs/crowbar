package wacogo

import "context"

type budgetChild struct {
	ProcessChild
	budget *Budget
}

func (child budgetChild) Read(
	ctx context.Context,
) (
	result Result[*ProcessChunk, Error],
	err error,
) {
	defer child.budget.Suspend(importProcessRead)()
	return child.ProcessChild.Read(ctx)
}

func (child budgetChild) Wait(
	ctx context.Context,
) (
	result Result[int32, Error],
	err error,
) {
	defer child.budget.Suspend(importProcessWait)()
	return child.ProcessChild.Wait(ctx)
}
