package snapshot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Records interface {
	Get(
		ctx context.Context,
		threadID string,
	) (
		thread.Record,
		error,
	)
}
