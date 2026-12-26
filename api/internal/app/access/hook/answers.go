package hook

import "context"

type Answers interface {
	Holds(
		askID string,
	) bool
	Await(
		ctx context.Context,
		askID string,
	) (
		[]byte,
		error,
	)
}
