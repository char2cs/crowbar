package lifecycle

import (
	"context"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type SpawnRecords interface {
	Get(
		ctx context.Context,
		id string,
	) (
		record.Record,
		error,
	)
	Apply(
		ctx context.Context,
		command asynxModels.Command[record.Record],
	) (
		record.Record,
		error,
	)
}
