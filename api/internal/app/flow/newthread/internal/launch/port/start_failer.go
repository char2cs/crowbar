package port

import "context"

type StartFailer interface {
	Run(
		ctx context.Context,
		id string,
		attempt int,
		cause error,
	) error
}
