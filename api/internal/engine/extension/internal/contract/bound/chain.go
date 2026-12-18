package bound

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

func BindChain(
	ctx context.Context,
	chain scope.Chain,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, contextChainKey{}, chain)
}

func Chain(
	ctx context.Context,
) (
	chain scope.Chain,
) {
	chain, _ = ctx.Value(contextChainKey{}).(scope.Chain)
	return chain
}
