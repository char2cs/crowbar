package compaction

import (
	"context"
)

type Compaction interface {
	Compact(
		ctx context.Context,
		threadID string,
	) error
}
