package newthread

import (
	"context"
)

type RetryFailer interface {
	Run(
		ctx context.Context,
		id string,
		cause error,
	) error
}
