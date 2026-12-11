package newthread

import (
	"context"
)

type RetryPlacer interface {
	Resolve(
		ctx context.Context,
		in PlaceInput,
	) (
		string,
		error,
	)
}
