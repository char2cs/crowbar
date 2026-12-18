package native

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type ViewRecords interface {
	Get(
		ctx context.Context,
		id string,
	) (
		thread.Record,
		error,
	)
}
