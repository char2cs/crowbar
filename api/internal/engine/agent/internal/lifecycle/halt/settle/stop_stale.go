package settle

import (
	"context"
)

type StopStale interface {
	Settle(
		ctx context.Context,
		threadID string,
	) error
}
