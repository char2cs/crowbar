package wire

import "context"

type Caller interface {
	Call(
		ctx context.Context,
		op string,
		fields map[string]any,
	) (
		Reply,
		error,
	)
}
