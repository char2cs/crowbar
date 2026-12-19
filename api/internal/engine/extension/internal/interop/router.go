package interop

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Router func(
	ctx context.Context,
	provider domain.ExtensionID,
	lane contract.InteropLane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain contract.ContextChain,
) (
	result string,
	err error,
)

func (r Router) Serve(
	ctx context.Context,
	provider domain.ExtensionID,
	lane contract.InteropLane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain contract.ContextChain,
) (
	result string,
	err error,
) {
	return r(ctx, provider, lane, iface, function, args, built, chain)
}
