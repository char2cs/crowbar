package contract

import "context"

func BindChain(
	ctx context.Context,
	chain ContextChain,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, contextChainKey{}, chain)
}

func BoundChain(
	ctx context.Context,
) (
	chain ContextChain,
) {
	chain, _ = ctx.Value(contextChainKey{}).(ContextChain)
	return chain
}
