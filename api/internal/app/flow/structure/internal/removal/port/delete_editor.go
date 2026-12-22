package port

import "context"

type DeleteEditor interface {
	Delete(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
}
