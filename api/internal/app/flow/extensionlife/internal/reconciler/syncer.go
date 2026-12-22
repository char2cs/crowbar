package reconciler

import "context"

type Syncer interface {
	Reconcile(
		ctx context.Context,
	) error
}
