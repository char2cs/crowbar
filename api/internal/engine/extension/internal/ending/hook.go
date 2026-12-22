package ending

import "context"

func With(
	ctx context.Context,
	ended func(cause error) error,
) context.Context {
	return context.WithValue(ctx, key{}, ended)
}

func Run(
	ctx context.Context,
	cause error,
) error {
	ended, found := ctx.Value(key{}).(func(cause error) error)
	if !found {
		return nil
	}
	return ended(cause)
}
