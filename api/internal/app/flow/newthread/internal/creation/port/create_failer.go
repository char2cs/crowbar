package port

import "context"

type CreateFailer interface {
	Run(
		ctx context.Context,
		id string,
		attempt int,
		cause error,
	) error
}
