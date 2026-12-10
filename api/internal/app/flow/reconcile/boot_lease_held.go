package reconcile

import "context"

type BootLeaseHeld interface {
	LapseAllHeld(
		ctx context.Context,
		reason string,
	) error
}
