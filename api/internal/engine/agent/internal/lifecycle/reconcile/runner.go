package reconcile

import (
	"context"
)

type Runner interface {
	Settle(
		ctx context.Context,
		threadID string,
	) error
}
