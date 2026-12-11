package runner

import "context"

type Answers interface {
	Holds(
		askID string,
	) bool
	Await(
		ctx context.Context,
		askID string,
	) (
		stdout []byte,
		err error,
	)
}
