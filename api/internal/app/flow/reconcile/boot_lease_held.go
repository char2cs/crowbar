package reconcile

import "context"

type BootLeaseHeld interface {
	LapseAllOpen(
		ctx context.Context,
		reason string,
	) error
}
