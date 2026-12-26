package settle

import (
	"context"
)

type Stale interface {
	Settle(
		ctx context.Context,
		threadID string,
	) error
}
