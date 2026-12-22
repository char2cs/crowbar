package courier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
)

type Courier interface {
	Pull(
		ctx context.Context,
		query inquiry.Query,
	) (
		contributions []collection.Contribution,
		err error,
	)
	Drain()
}
