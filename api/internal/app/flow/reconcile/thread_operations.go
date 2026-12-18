package reconcile

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type ThreadOperations interface {
	OpenOfThread(
		ctx context.Context,
		thread string,
	) (
		[]domainoperation.Operation,
		error,
	)
}
