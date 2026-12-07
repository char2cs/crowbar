package auth

import "context"

type PairedClient struct {
	ID   string
	Name string
}

func WithPairedClient(
	ctx context.Context,
	client PairedClient,
) context.Context {
	return context.WithValue(ctx, contextKey{}, client)
}

func PairedClientFrom(
	ctx context.Context,
) (
	PairedClient,
	bool,
) {
	client, ok := ctx.Value(contextKey{}).(PairedClient)
	return client, ok
}
