package operation

import "context"

type Canceller interface {
	Cancelled(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
