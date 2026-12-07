package shell

import "context"

type caller interface {
	Call(
		ctx context.Context,
		op string,
		fields map[string]any,
	) (
		Reply,
		error,
	)
}
