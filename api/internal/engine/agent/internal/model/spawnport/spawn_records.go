package spawnport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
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
