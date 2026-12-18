package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type NativeViewRecords interface {
	Get(
		ctx context.Context,
		id string,
	) (
		record.Record,
		error,
	)
}
