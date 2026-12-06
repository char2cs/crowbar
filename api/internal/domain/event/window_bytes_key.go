package event

import "context"

type windowBytesKey struct{}

func WithWindowBytes(
	ctx context.Context,
	n int64,
) context.Context {
	if n <= 0 {
		return ctx
	}
	return context.WithValue(ctx, windowBytesKey{}, n)
}

func WindowBytes(
	ctx context.Context,
) int64 {
	n, _ := ctx.Value(windowBytesKey{}).(int64)
	return n
}
