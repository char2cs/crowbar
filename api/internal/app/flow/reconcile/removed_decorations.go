package reconcile

import "context"

type RemovedDecorations interface {
	DeleteTarget(
		ctx context.Context,
		space string,
		kind string,
		id string,
	) error
	CloseSpace(
		ctx context.Context,
		space string,
	) error
}
