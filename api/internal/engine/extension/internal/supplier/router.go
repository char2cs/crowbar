package supplier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Router func(
	ctx context.Context,
	provider extension.ID,
	lane interopport.InteropLane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain bound.ContextChain,
) (
	result string,
	err error,
)

func (r Router) Serve(
	ctx context.Context,
	provider extension.ID,
	lane interopport.InteropLane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain bound.ContextChain,
) (
	result string,
	err error,
) {
	return r(ctx, provider, lane, iface, function, args, built, chain)
}
