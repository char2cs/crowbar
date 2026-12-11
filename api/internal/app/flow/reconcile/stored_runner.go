package reconcile

import "context"

type StoredRunner interface {
	Run(
		ctx context.Context,
		run StoredRun,
	) error
}
