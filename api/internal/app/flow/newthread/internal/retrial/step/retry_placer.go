package step

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
)

type RetryPlacer interface {
	Resolve(
		ctx context.Context,
		in input.Placement,
	) (
		string,
		error,
	)
}
