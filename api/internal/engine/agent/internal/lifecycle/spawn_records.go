package lifecycle

import (
	"context"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SpawnRecords interface {
	Get(
		ctx context.Context,
		id string,
	) (
		thread.Record,
		error,
	)
	Apply(
		ctx context.Context,
		command asynxModels.Command[thread.Record],
	) (
		thread.Record,
		error,
	)
}
