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
	DeleteStopping(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
}
