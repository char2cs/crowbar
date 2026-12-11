package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
)

type Puller interface {
	Pull(
		ctx context.Context,
		query slot.Query,
	) (
		[]slot.Contribution,
		error,
	)
}
