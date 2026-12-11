package port

import "context"

type Spaces interface {
	Open(
		ctx context.Context,
	) (
		ids []string,
		err error,
	)
}
