package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SourceOperationsLister interface {
	List(
		ctx context.Context,
	) (
		[]operation.Operation,
		error,
	)
}
