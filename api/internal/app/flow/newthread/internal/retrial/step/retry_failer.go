package step

import (
	"context"
)

type RetryFailer interface {
	Run(
		ctx context.Context,
		id string,
		attempt int,
		cause error,
	) error
}
