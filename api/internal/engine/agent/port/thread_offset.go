package port

import "context"

type ThreadOffset interface {
	Offset(
		ctx context.Context,
	) (
		int64,
		error,
	)
}
