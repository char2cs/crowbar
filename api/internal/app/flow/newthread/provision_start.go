package newthread

import "context"

type ProvisionStart interface {
	Run(
		ctx context.Context,
		in StartInput,
	) (
		bool,
		error,
	)
}
