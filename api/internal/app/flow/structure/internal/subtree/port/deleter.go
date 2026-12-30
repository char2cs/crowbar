package port

import "context"

type Deleter interface {
	DeleteUnless(
		ctx context.Context,
		id string,
		keep func(context.Context, string) (bool, error),
	) (
		bool,
		error,
	)
}
