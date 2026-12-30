package port

import "context"

type Deleter interface {
	Delete(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
}
