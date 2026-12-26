package reconcile

import (
	"context"
)

type Settle interface {
	Settle(
		ctx context.Context,
		threadID string,
	) error
}
