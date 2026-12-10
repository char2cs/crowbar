package reconcile

import "context"

type BootLeaseOrphans interface {
	Sweep(
		ctx context.Context,
	) error
}
