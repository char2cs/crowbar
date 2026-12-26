package store

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
)

type Parked func(
	ctx context.Context,
	threadID string,
	cause error,
)

func ParkedHandler(
	parked Parked,
) asynxModels.DeliveryErrorHandler[record.Record] {
	return func(
		ctx context.Context,
		evt asynxModels.Event[record.Record],
		err error,
		_ int,
	) {
		if errors.Is(err, asynxModels.ErrDeliveryParked) {
			parked(ctx, evt.Aggregate.ID, err)
		}
	}
}
