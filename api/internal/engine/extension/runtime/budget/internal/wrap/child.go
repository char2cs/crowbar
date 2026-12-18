package wrap

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetChild struct {
	wit.ProcessChild
	budget block.Suspender
}

func (child budgetChild) Read(
	ctx context.Context,
) (
	result wit.Result[*wit.ProcessChunk, wit.Error],
	err error,
) {
	defer child.budget.Suspend(block.ProcessRead)()
	return child.ProcessChild.Read(ctx)
}

func (child budgetChild) Wait(
	ctx context.Context,
) (
	result wit.Result[int32, wit.Error],
	err error,
) {
	defer child.budget.Suspend(block.ProcessWait)()
	return child.ProcessChild.Wait(ctx)
}
