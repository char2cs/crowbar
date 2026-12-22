package port

import "context"

type CreateFailer interface {
	Run(
		ctx context.Context,
		id string,
		cause error,
	) error
}
