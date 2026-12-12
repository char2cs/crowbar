package structure

import "context"

type DeleteThreads interface {
	State(
		ctx context.Context,
		id string,
	) (
		string,
		error,
	)
	Delete(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
}
