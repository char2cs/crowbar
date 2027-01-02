package detached

import "context"

type Finisher interface {
	Finish(
		request context.Context,
		work func(
			ctx context.Context,
		) error,
	) error
}
