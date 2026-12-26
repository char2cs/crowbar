package controlling

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Controller interface {
	Cancel(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	Retry(
		ctx context.Context,
		space string,
		folder string,
	) error
}
