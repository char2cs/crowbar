package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type NativeViewRecords interface {
	Get(
		ctx context.Context,
		id string,
	) (
		thread.Record,
		error,
	)
}
