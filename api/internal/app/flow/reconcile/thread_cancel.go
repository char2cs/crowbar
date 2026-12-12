package reconcile

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type ThreadCancel interface {
	Cancel(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
}
