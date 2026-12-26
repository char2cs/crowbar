package expiry

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Operations interface {
	Settle(
		ctx context.Context,
		id string,
		act func(domainoperation.Operation) error,
	) error
}
