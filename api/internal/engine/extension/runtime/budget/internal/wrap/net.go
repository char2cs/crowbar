package wrap

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetNet struct {
	wit.Net
	budget block.Suspender
}

func (net budgetNet) Fetch(
	ctx context.Context,
	req wit.NetRequest,
) (
	result wit.Result[wit.NetResponse, wit.Error],
	err error,
) {
	defer net.budget.Suspend(block.NetFetch)()
	return net.Net.Fetch(ctx, req)
}
