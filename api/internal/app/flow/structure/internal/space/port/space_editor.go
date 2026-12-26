package port

import "context"

type SpaceEditor interface {
	Stop(
		ctx context.Context,
		id string,
	) error
	Delete(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
}
