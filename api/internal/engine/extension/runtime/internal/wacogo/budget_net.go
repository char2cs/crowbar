package wacogo

import "context"

type budgetNet struct {
	Net
	budget *Budget
}

func (net budgetNet) Fetch(
	ctx context.Context,
	req NetRequest,
) (
	result Result[NetResponse, Error],
	err error,
) {
	defer net.budget.Suspend(importNetFetch)()
	return net.Net.Fetch(ctx, req)
}
