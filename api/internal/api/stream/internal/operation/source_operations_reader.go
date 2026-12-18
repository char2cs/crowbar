package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Reader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		*operation.Operation,
		error,
	)
}
