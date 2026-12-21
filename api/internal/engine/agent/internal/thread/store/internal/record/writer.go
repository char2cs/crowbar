package record

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
)

type Writer interface {
	Apply(
		ctx context.Context,
		command asynxModels.Command[modelrecord.Record],
	) (
		applied modelrecord.Record,
		err error,
	)
	Forget(
		ctx context.Context,
		id string,
	) error
}
