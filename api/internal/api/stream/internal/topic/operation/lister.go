package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Lister interface {
	List(
		ctx context.Context,
	) (
		[]operation.Operation,
		error,
	)
}
