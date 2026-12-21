package wrap

import (
	"context"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetNet struct {
	witnet.Host
	budget block.Suspender
}

func (net budgetNet) Fetch(
	ctx context.Context,
	req witnet.Request,
) (
	result witabi.Result[witnet.Response, wittypes.Error],
	err error,
) {
	defer net.budget.Suspend(block.NetFetch)()
	return net.Host.Fetch(ctx, req)
}
