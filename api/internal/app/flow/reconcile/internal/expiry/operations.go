package expiry

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Operations interface {
	Get(
		ctx context.Context,
		id string,
	) (
		*domainoperation.Operation,
		error,
	)
}
