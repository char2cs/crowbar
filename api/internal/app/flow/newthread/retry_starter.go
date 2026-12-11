package newthread

import (
	"context"
)

type RetryStarter interface {
	Run(
		ctx context.Context,
		in StartInput,
	) (
		bool,
		error,
	)
}
