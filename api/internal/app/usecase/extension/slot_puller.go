package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
)

type SlotPuller interface {
	Pull(
		ctx context.Context,
		query slot.Query,
	) (
		contributions []slot.Contribution,
		err error,
	)
}
