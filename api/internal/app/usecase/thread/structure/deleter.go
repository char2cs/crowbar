package structure

import "context"

type Deleter interface {
	Thread(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
}
