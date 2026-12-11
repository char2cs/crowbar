package newthread

import "context"

type SubmitPlacer interface {
	Resolve(
		ctx context.Context,
		in PlaceInput,
	) (
		string,
		error,
	)
}
