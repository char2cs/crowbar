package operation

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Progressor interface {
	Progress(
		ctx context.Context,
		id string,
		item domainoperation.Item,
	) (
		domainoperation.Operation,
		error,
	)
}
