package claim

import "context"

type Locks interface {
	Lock(
		ctx context.Context,
		id string,
	) (
		unlock func(),
		err error,
	)
}
