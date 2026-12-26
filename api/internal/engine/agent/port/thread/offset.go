package thread

import "context"

type Offset interface {
	Offset(
		ctx context.Context,
	) (
		int64,
		error,
	)
}
