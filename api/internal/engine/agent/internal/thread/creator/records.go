package creator

import (
	"context"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Records interface {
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
	Deleted(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
