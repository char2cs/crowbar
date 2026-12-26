package remover

import (
	"context"
)

type Records interface {
	Forget(
		ctx context.Context,
		id string,
	) error
}
