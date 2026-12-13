package thread

import (
	"context"
	"errors"

	asynxModels "github.com/char2cs/asynx/models"
)

type Parked func(
	ctx context.Context,
	threadID string,
	cause error,
)

func ParkedHandler(
	parked Parked,
) asynxModels.DeliveryErrorHandler[Record] {
	return func(
		ctx context.Context,
		evt asynxModels.Event[Record],
		err error,
		_ int,
	) {
		if errors.Is(err, asynxModels.ErrDeliveryParked) {
			parked(ctx, evt.Aggregate.ID, err)
		}
	}
}
