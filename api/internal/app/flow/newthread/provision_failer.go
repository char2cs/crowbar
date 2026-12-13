package newthread

import "context"

type ProvisionFailer interface {
	Run(
		ctx context.Context,
		id string,
		cause error,
	) error
}
