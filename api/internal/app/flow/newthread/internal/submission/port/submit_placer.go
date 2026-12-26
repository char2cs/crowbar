package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
)

type SubmitPlacer interface {
	Resolve(
		ctx context.Context,
		in input.Placement,
	) (
		string,
		error,
	)
}
