package newthread

import "context"

type StartFailer interface {
	Run(
		ctx context.Context,
		id string,
		cause error,
	) error
}
