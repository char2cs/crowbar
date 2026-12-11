package reconcile

import "context"

type RetryRunner interface {
	Run(
		ctx context.Context,
		run RetryRun,
	) error
}
