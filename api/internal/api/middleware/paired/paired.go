package paired

import "context"

func With(
	ctx context.Context,
	client Client,
) context.Context {
	return context.WithValue(ctx, contextKey{}, client)
}

func From(
	ctx context.Context,
) (
	Client,
	bool,
) {
	client, ok := ctx.Value(contextKey{}).(Client)
	return client, ok
}
