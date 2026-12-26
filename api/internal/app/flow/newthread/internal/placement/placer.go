package placement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
)

type Placer interface {
	Resolve(
		ctx context.Context,
		in input.Placement,
	) (
		folder string,
		err error,
	)
}
