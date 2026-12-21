package native

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type ViewRecords interface {
	Get(
		ctx context.Context,
		id string,
	) (
		record.Record,
		error,
	)
}
