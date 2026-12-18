package recovery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Failer interface {
	Fail(
		ctx context.Context,
		id string,
		reason string,
	) (
		record.Record,
		error,
	)
}
