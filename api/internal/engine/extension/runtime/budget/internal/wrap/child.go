package wrap

import (
	"context"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetChild struct {
	witprocess.Child
	budget block.Suspender
}

func (child budgetChild) Read(
	ctx context.Context,
) (
	result witabi.Result[*witprocess.Chunk, wittypes.Error],
	err error,
) {
	defer child.budget.Suspend(block.ProcessRead)()
	return child.Child.Read(ctx)
}

func (child budgetChild) Wait(
	ctx context.Context,
) (
	result witabi.Result[int32, wittypes.Error],
	err error,
) {
	defer child.budget.Suspend(block.ProcessWait)()
	return child.Child.Wait(ctx)
}
