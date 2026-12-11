package reconcile

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type StoredOperations interface {
	Unfinished(
		ctx context.Context,
	) (
		[]domainoperation.Operation,
		error,
	)
}
