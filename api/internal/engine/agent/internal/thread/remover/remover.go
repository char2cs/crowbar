package remover

import (
	"context"
)

type Remover interface {
	Delete(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
	DeleteUnless(
		ctx context.Context,
		id string,
		keep func(context.Context, string) (bool, error),
	) (
		bool,
		error,
	)
	DeleteStopping(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
}
